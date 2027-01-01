// Projects, sessions and messages of the Dungeon Master page.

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
	// ErrDungeonMasterNotFound: no such row for this wallet. Another wallet's
	// row is reported the same way.
	ErrDungeonMasterNotFound = errors.New("embassydb: dungeon master record not found")
	// ErrDungeonMasterLimit: the wallet reached a session, project or message cap.
	ErrDungeonMasterLimit = errors.New("embassydb: dungeon master limit reached")
)

// Per-wallet caps, so one wallet cannot fill the node's disk.
const (
	DungeonMasterMaxSessions = 200
	DungeonMasterMaxProjects = 50
	DungeonMasterMaxMessages = 200 // per session
)

// DungeonMasterProject groups sessions under shared instructions.
type DungeonMasterProject struct {
	ID           int64
	Name         string
	Description  string
	CreatedAt    int64
	UpdatedAt    int64
	SessionCount int
}

// DungeonMasterSession is one conversation. MessageCount is filled by
// Sessions, Messages by Session.
type DungeonMasterSession struct {
	ID           int64
	ProjectID    *int64
	Title        string
	Problem      string
	Pinned       bool
	Suggestion   string // JSON, "" = no team yet
	CreatedAt    int64
	UpdatedAt    int64
	MessageCount int
	Messages     []DungeonMasterMessage `gorm:"-"`
}

// DungeonMasterMessage is one transcript line. Role is user or agent.
type DungeonMasterMessage struct {
	Role       string
	AgentTitle string
	Content    string
	Events     string // JSON list, "" = none
	SentAt     int64
}

// DungeonMasterPatch changes only its non-nil fields. ProjectID 0 clears it.
type DungeonMasterPatch struct {
	Title     *string
	Pinned    *bool
	ProjectID *int64
}

// DungeonMaster stores Dungeon Master conversations, scoped to one wallet per call.
type DungeonMaster struct{ db *gorm.DB }

// NewDungeonMaster wraps db. The schema must already be migrated.
func NewDungeonMaster(db *gorm.DB) *DungeonMaster { return &DungeonMaster{db: db} }

func dungeonMasterID() (int64, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0, err
	}
	return int64(binary.BigEndian.Uint64(b[:])>>12) | 1, nil
}

func affected(res *gorm.DB) error {
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrDungeonMasterNotFound
	}
	return res.Error
}

// Projects lists the wallet's projects, last changed first.
func (g *DungeonMaster) Projects(ctx context.Context, wallet string) ([]DungeonMasterProject, error) {
	rows := []DungeonMasterProject{}
	err := g.db.WithContext(ctx).Raw(`SELECT p.id, p.name, p.description, p.created_at, p.updated_at,
		(SELECT COUNT(*) FROM embassy_gm_sessions s WHERE s.project_id = p.id AND s.wallet = p.wallet) AS session_count
		FROM embassy_gm_projects p WHERE p.wallet = ? ORDER BY p.updated_at DESC, p.id`, strings.ToLower(wallet)).Scan(&rows).Error
	return rows, err
}

// Project returns one project of the wallet.
func (g *DungeonMaster) Project(ctx context.Context, wallet string, id int64) (DungeonMasterProject, error) {
	var p DungeonMasterProject
	return p, affected(g.db.WithContext(ctx).Raw("SELECT id, name, description, created_at, updated_at FROM embassy_gm_projects WHERE id = ? AND wallet = ?",
		id, strings.ToLower(wallet)).Scan(&p))
}

// CreateProject adds a project.
func (g *DungeonMaster) CreateProject(ctx context.Context, wallet, name, description string) (DungeonMasterProject, error) {
	w, now := strings.ToLower(wallet), time.Now().UnixMilli()
	id, err := dungeonMasterID()
	if err != nil {
		return DungeonMasterProject{}, err
	}
	p := DungeonMasterProject{ID: id, Name: name, Description: description, CreatedAt: now, UpdatedAt: now}
	var n int64
	if err := g.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM embassy_gm_projects WHERE wallet = ?", w).Scan(&n).Error; err != nil {
		return p, err
	}
	if n >= DungeonMasterMaxProjects {
		return p, ErrDungeonMasterLimit
	}
	return p, g.db.WithContext(ctx).Exec("INSERT INTO embassy_gm_projects (id, wallet, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		id, w, name, description, now, now).Error
}

// UpdateProject replaces the name and instructions.
func (g *DungeonMaster) UpdateProject(ctx context.Context, wallet string, id int64, name, description string) error {
	return affected(g.db.WithContext(ctx).Exec("UPDATE embassy_gm_projects SET name = ?, description = ?, updated_at = ? WHERE id = ? AND wallet = ?",
		name, description, time.Now().UnixMilli(), id, strings.ToLower(wallet)))
}

// DeleteProject removes the project and keeps its sessions, without a project.
func (g *DungeonMaster) DeleteProject(ctx context.Context, wallet string, id int64) error {
	w := strings.ToLower(wallet)
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := affected(tx.Exec("DELETE FROM embassy_gm_projects WHERE id = ? AND wallet = ?", id, w)); err != nil {
			return err
		}
		return tx.Exec("UPDATE embassy_gm_sessions SET project_id = NULL WHERE project_id = ? AND wallet = ?", id, w).Error
	})
}

// Sessions lists the wallet's conversations without their messages, newest first.
func (g *DungeonMaster) Sessions(ctx context.Context, wallet string) ([]DungeonMasterSession, error) {
	rows := []DungeonMasterSession{}
	err := g.db.WithContext(ctx).Raw(`SELECT s.id, s.project_id, s.title, s.problem, s.pinned, s.created_at, s.updated_at,
		(SELECT COUNT(*) FROM embassy_gm_messages m WHERE m.session_id = s.id) AS message_count
		FROM embassy_gm_sessions s WHERE s.wallet = ? ORDER BY s.updated_at DESC, s.id`, strings.ToLower(wallet)).Scan(&rows).Error
	return rows, err
}

// Session returns one conversation with its transcript.
func (g *DungeonMaster) Session(ctx context.Context, wallet string, id int64) (DungeonMasterSession, error) {
	var s DungeonMasterSession
	if err := affected(g.db.WithContext(ctx).Raw(`SELECT id, project_id, title, problem, pinned, suggestion, created_at, updated_at
		FROM embassy_gm_sessions WHERE id = ? AND wallet = ?`, id, strings.ToLower(wallet)).Scan(&s)); err != nil {
		return s, err
	}
	s.Messages = []DungeonMasterMessage{}
	err := g.db.WithContext(ctx).Raw("SELECT role, agent_title, content, events, sent_at FROM embassy_gm_messages WHERE session_id = ? ORDER BY seq", id).Scan(&s.Messages).Error
	s.MessageCount = len(s.Messages)
	return s, err
}

// CheckRoom reports ErrDungeonMasterLimit when a new session would exceed the cap.
func (g *DungeonMaster) CheckRoom(ctx context.Context, wallet string) error {
	var n int64
	if err := g.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM embassy_gm_sessions WHERE wallet = ?", strings.ToLower(wallet)).Scan(&n).Error; err != nil {
		return err
	}
	if n >= DungeonMasterMaxSessions {
		return ErrDungeonMasterLimit
	}
	return nil
}

// SaveTurn appends msgs to s and stores s.Suggestion, all or nothing. A
// session with ID 0 is created and the new id returned. A session deleted
// while the model was answering is not brought back.
func (g *DungeonMaster) SaveTurn(ctx context.Context, wallet string, s DungeonMasterSession, msgs []DungeonMasterMessage) (int64, error) {
	w, now := strings.ToLower(wallet), time.Now().UnixMilli()
	err := g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if s.ID == 0 {
			id, err := dungeonMasterID()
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
		if seq+int64(len(msgs)) > DungeonMasterMaxMessages {
			return ErrDungeonMasterLimit
		}
		for _, m := range msgs {
			seq++
			if err := tx.Exec("INSERT INTO embassy_gm_messages (session_id, seq, role, agent_title, content, events, sent_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
				s.ID, seq, m.Role, m.AgentTitle, m.Content, m.Events, now).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return s.ID, err
}

// UpdateSession renames, pins or moves a session. updated_at stays, so the
// list keeps its conversation order.
func (g *DungeonMaster) UpdateSession(ctx context.Context, wallet string, id int64, p DungeonMasterPatch) error {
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
func (g *DungeonMaster) DeleteSession(ctx context.Context, wallet string, id int64) error {
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := affected(tx.Exec("DELETE FROM embassy_gm_sessions WHERE id = ? AND wallet = ?", id, strings.ToLower(wallet))); err != nil {
			return err
		}
		return tx.Exec("DELETE FROM embassy_gm_messages WHERE session_id = ?", id).Error
	})
}
