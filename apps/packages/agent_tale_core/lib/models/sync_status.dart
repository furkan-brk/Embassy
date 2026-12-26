// Formalized SyncStatus model for Agent Tale.
// Standard pattern: enum (idle/dirty/saving/saved/error) + state object.

enum SyncStatus { idle, dirty, saving, saved, error }

class SyncStatusState {
  final SyncStatus status;
  final String? message;
  final DateTime? lastSyncedAt;

  const SyncStatusState({
    this.status = SyncStatus.idle,
    this.message,
    this.lastSyncedAt,
  });

  bool get isIdle => status == SyncStatus.idle;
  bool get isDirty => status == SyncStatus.dirty;
  bool get isSaving => status == SyncStatus.saving;
  bool get isSaved => status == SyncStatus.saved;
  bool get isError => status == SyncStatus.error;

  SyncStatusState copyWith({
    SyncStatus? status,
    String? message,
    DateTime? lastSyncedAt,
  }) {
    return SyncStatusState(
      status: status ?? this.status,
      message: message ?? this.message,
      lastSyncedAt: lastSyncedAt ?? this.lastSyncedAt,
    );
  }
}
