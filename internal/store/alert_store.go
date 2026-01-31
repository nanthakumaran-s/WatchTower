package store

import (
	"encoding/json"
	"time"

	"github.com/nanthakumaran/watchtower/internal/domain"
	"go.etcd.io/bbolt"
)

type AlertStore struct {
	db *bbolt.DB
}

func NewAlertStore(path string) (*AlertStore, error) {
	db, err := bbolt.Open(path, 0600, &bbolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return nil, err
	}

	err = db.Update(func(tx *bbolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte("alerts"))
		return err
	})
	if err != nil {
		return nil, err
	}

	return &AlertStore{db: db}, nil
}

func (s *AlertStore) Save(alert domain.Alert) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("alerts"))
		data, err := json.Marshal(alert)
		if err != nil {
			return err
		}
		return b.Put([]byte(alert.ID), data)
	})
}

func (s *AlertStore) List() ([]domain.Alert, error) {
	var alerts []domain.Alert
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("alerts"))
		return b.ForEach(func(k, v []byte) error {
			var alert domain.Alert
			if err := json.Unmarshal(v, &alert); err != nil {
				return err
			}
			alerts = append(alerts, alert)
			return nil
		})
	})
	return alerts, err
}

func (s *AlertStore) Close() error {
	return s.db.Close()
}
