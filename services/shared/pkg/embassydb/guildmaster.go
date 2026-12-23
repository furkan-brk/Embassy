package embassydb

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

var (
	// ErrGuildMasterNotFound: no such row for this wallet. Another wallet's
	// row is reported the same way.
	ErrGuildMasterNotFound = errors.New("embassydb: guild master record not found")
	// ErrGuildMasterLimit: the wallet reached a session, project or message cap.
	ErrGuildMasterLimit = errors.New("embassydb: guild master limit reached")
)

// Per-wallet caps, so one wallet cannot fill the node's disk.
const (
	GuildMasterMaxSessions = 200
	GuildMasterMaxProjects = 50
	GuildMasterMaxMessages = 200 // per session
)

// GuildMasterProject groups sessions under shared instructions.
type GuildMasterProject struct {
	ID           int64
	Name         string
	Description  string
	CreatedAt    int64
	UpdatedAt    int64
	SessionCount int
}

// GuildMasterSession is one conversation. MessageCount is filled by
// Sessions, Messages by Session.
type GuildMasterSession struct {
	ID           int64
	ProjectID    *int64
	Title        string
	Problem      string
	Pinned       bool
	Suggestion   string // JSON, "" = no team yet
	CreatedAt    int64
	UpdatedAt    int64
	MessageCount int
	Messages     []GuildMasterMessage `gorm:"-"`
}

// GuildMasterMessage is one transcript line. Role is user or agent.
type GuildMasterMessage struct {
	Role       string
	AgentTitle string
	Content    string
	SentAt     int64
}

// GuildMasterPatch changes only its non-nil fields. ProjectID 0 clears it.
type GuildMasterPatch struct {
	Title     *string
	Pinned    *bool
	ProjectID *int64
}

// GuildMaster stores Guild Master conversations, scoped to one wallet per call.
type GuildMaster struct{ db *gorm.DB }

// NewGuildMaster wraps db. The schema must already be migrated.
func NewGuildMaster(db *gorm.DB) *GuildMaster { return &GuildMaster{db: db} }

func guildMasterID() (int64, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0, err
	}
	return int64(binary.BigEndian.Uint64(b[:])>>12) | 1, nil
}

func affected(res *gorm.DB) error {
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrGuildMasterNotFound
	}
	return res.Error
}

// Projects lists the wallet's projects, last changed first.
func (g *GuildMaster) Projects(ctx context.Context, wallet string) ([]GuildMasterProject, error) {
	rows := []GuildMasterProject{}
	err := g.db.WithContext(ctx).Raw(`SELECT p.id, p.name, p.description, p.created_at, p.updated_at,
		(SELECT COUNT(*) FROM embassy_gm_sessions s WHERE s.project_id = p.id AND s.wallet = p.wallet) AS session_count
		FROM embassy_gm_projects p WHERE p.wallet = ? ORDER BY p.updated_at DESC, p.id`, strings.ToLower(wallet)).Scan(&rows).Error
	return rows, err
}

// Project returns one project of the wallet.
func (g *GuildMaster) Project(ctx context.Context, wallet string, id int64) (GuildMasterProject, error) {
	var p GuildMasterProject
	return p, affected(g.db.WithContext(ctx).Raw("SELECT id, name, description, created_at, updated_at FROM embassy_gm_projects WHERE id = ? AND wallet = ?",
		id, strings.ToLower(wallet)).Scan(&p))
}

// CreateProject adds a project.
func (g *GuildMaster) CreateProject(ctx context.Context, wallet, name, description string) (GuildMasterProject, error) {
	w, now := strings.ToLower(wallet), time.Now().UnixMilli()
	id, err := guildMasterID()
	if err != nil {
		return GuildMasterProject{}, err
	}
	p := GuildMasterProject{ID: id, Name: name, Description: description, CreatedAt: now, UpdatedAt: now}
	var n int64
	if err := g.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM embassy_gm_projects WHERE wallet = ?", w).Scan(&n).Error; err != nil {
		return p, err
	}
	if n >= GuildMasterMaxProjects {
		return p, ErrGuildMasterLimit
	}
	return p, g.db.WithContext(ctx).Exec("INSERT INTO embassy_gm_projects (id, wallet, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		id, w, name, description, now, now).Error
}

// UpdateProject replaces the name and instructions.
func (g *GuildMaster) UpdateProject(ctx context.Context, wallet string, id int64, name, description string) error {
	return affected(g.db.WithContext(ctx).Exec("UPDATE embassy_gm_projects SET name = ?, description = ?, updated_at = ? WHERE id = ? AND wallet = ?",
		name, description, time.Now().UnixMilli(), id, strings.ToLower(wallet)))
}

// DeleteProject removes the project and keeps its sessions, without a project.
func (g *GuildMaster) DeleteProject(ctx context.Context, wallet string, id int64) error {
	w := strings.ToLower(wallet)
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := affected(tx.Exec("DELETE FROM embassy_gm_projects WHERE id = ? AND wallet = ?", id, w)); err != nil {
			return err
		}
		return tx.Exec("UPDATE embassy_gm_sessions SET project_id = NULL WHERE project_id = ? AND wallet = ?", id, w).Error
	})
}

// Sessions lists the wallet's conversations without their messages, newest first.
func (g *GuildMaster) Sessions(ctx context.Context, wallet string) ([]GuildMasterSession, error) {
	rows := []GuildMasterSession{}
	err := g.db.WithContext(ctx).Raw(`SELECT s.id, s.project_id, s.title, s.problem, s.pinned, s.created_at, s.updated_at,
		(SELECT COUNT(*) FROM embassy_gm_messages m WHERE m.session_id = s.id) AS message_count
		FROM embassy_gm_sessions s WHERE s.wallet = ? ORDER BY s.updated_at DESC, s.id`, strings.ToLower(wallet)).Scan(&rows).Error
	return rows, err
}

// Session returns one conversation with its transcript.
func (g *GuildMaster) Session(ctx context.Context, wallet string, id int64) (GuildMasterSession, error) {
	var s GuildMasterSession
	if err := affected(g.db.WithContext(ctx).Raw(`SELECT id, project_id, title, problem, pinned, suggestion, created_at, updated_at
		FROM embassy_gm_sessions WHERE id = ? AND wallet = ?`, id, strings.ToLower(wallet)).Scan(&s)); err != nil {
		return s, err
	}
	s.Messages = []GuildMasterMessage{}
	err := g.db.WithContext(ctx).Raw("SELECT role, agent_title, content, sent_at FROM embassy_gm_messages WHERE session_id = ? ORDER BY seq", id).Scan(&s.Messages).Error
	s.MessageCount = len(s.Messages)
	return s, err
}

// CheckRoom reports ErrGuildMasterLimit when a new session would exceed the cap.
func (g *GuildMaster) CheckRoom(ctx context.Context, wallet string) error {
	var n int64
	if err := g.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM embassy_gm_sessions WHERE wallet = ?", strings.ToLower(wallet)).Scan(&n).Error; err != nil {
		return err
	}
	if n >= GuildMasterMaxSessions {
		return ErrGuildMasterLimit
	}
	return nil
}

// SaveTurn appends msgs to s and stores s.Suggestion, all or nothing. A
// session with ID 0 is created and the new id returned. A session deleted
// while the model was answering is not brought back.
func (g *GuildMaster) SaveTurn(ctx context.Context, wallet string, s GuildMasterSession, msgs []GuildMasterMessage) (int64, error) {
	w, now := strings.ToLower(wallet), time.Now().UnixMilli()
	err := g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if s.ID == 0 {
			id, err := guildMasterID()
			if err != nil {
				return err
			}
			s.ID = id
			if err := tx.Exec(`INSERT INTO embassy_gm_sessions (id, wallet, project_id, title, problem, suggestion, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, id, w, s.ProjectID, s.Title, s.Problem, s.Suggestion, now, now).Error; err != nil {
				return err
			}
		} else if err := affected(tx.Exec("UPDATE embassy_gm_sessions SET suggestion = ?, updated_at = ? WHERE id = ? AND wallet = ?",
			s.Suggestion, now, s.ID, w)); err != nil {
			return err
		}
		var seq int64
		if err := tx.Raw("SELECT COALESCE(MAX(seq), 0) FROM embassy_gm_messages WHERE session_id = ?", s.ID).Scan(&seq).Error; err != nil {
			return err
		}
		if seq+int64(len(msgs)) > GuildMasterMaxMessages {
			return ErrGuildMasterLimit
		}
		for _, m := range msgs {
			seq++
			if err := tx.Exec("INSERT INTO embassy_gm_messages (session_id, seq, role, agent_title, content, sent_at) VALUES (?, ?, ?, ?, ?, ?)",
				s.ID, seq, m.Role, m.AgentTitle, m.Content, now).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return s.ID, err
}

// UpdateSession renames, pins or moves a session. updated_at stays, so the
// list keeps its conversation order.
func (g *GuildMaster) UpdateSession(ctx context.Context, wallet string, id int64, p GuildMasterPatch) error {
	w := strings.ToLower(wallet)
	set, args := []string{}, []any{}
	if p.Title != nil {
		set, args = append(set, "title = ?"), append(args, *p.Title)
	}
	if p.Pinned != nil {
		set, args = append(set, "pinned = ?"), append(args, *p.Pinned)
	}
	if p.ProjectID != nil {
		if *p.ProjectID == 0 {
			set = append(set, "project_id = NULL")
		} else {
			if _, err := g.Project(ctx, w, *p.ProjectID); err != nil {
				return err
			}
			set, args = append(set, "project_id = ?"), append(args, *p.ProjectID)
		}
	}
	if len(set) == 0 {
		_, err := g.Session(ctx, w, id)
		return err
	}
	return affected(g.db.WithContext(ctx).Exec("UPDATE embassy_gm_sessions SET "+strings.Join(set, ", ")+" WHERE id = ? AND wallet = ?", append(args, id, w)...))
}

// DeleteSession removes a session and its messages.
func (g *GuildMaster) DeleteSession(ctx context.Context, wallet string, id int64) error {
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := affected(tx.Exec("DELETE FROM embassy_gm_sessions WHERE id = ? AND wallet = ?", id, strings.ToLower(wallet))); err != nil {
			return err
		}
		return tx.Exec("DELETE FROM embassy_gm_messages WHERE session_id = ?", id).Error
	})
}
