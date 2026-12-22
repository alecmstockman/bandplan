package reminders

import "database/sql"

type Service struct {
	store *Store
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Service) CreateBandReminders(bandId, userID string, reminder ReminderInput) error {

	return nil
}
