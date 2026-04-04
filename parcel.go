package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	query := `INSERT INTO parcel (client, status, address, created_at) 
	          VALUES (?, ?, ?, ?)`

	result, err := s.db.Exec(query, p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, fmt.Errorf("ошибка при добавлении посылки: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ошибка при получении ID: %w", err)
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	query := `SELECT number, client, status, address, created_at 
	          FROM parcel WHERE number = ?`

	p := Parcel{}
	err := s.db.QueryRow(query, number).Scan(
		&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt,
	)

	if err != nil {
		return p, fmt.Errorf("ошибка при получении посылки: %w", err)
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	query := `SELECT number, client, status, address, created_at 
	          FROM parcel WHERE client = ?`

	rows, err := s.db.Query(query, client)
	if err != nil {
		return nil, fmt.Errorf("ошибка при выполнении запроса: %w", err)
	}
	defer rows.Close()

	var res []Parcel

	for rows.Next() {
		p := Parcel{}
		err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании строки: %w", err)
		}
		res = append(res, p)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при итерации по строкам: %w", err)
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	query := `UPDATE parcel SET status = ? WHERE number = ?`

	result, err := s.db.Exec(query, status, number)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении статуса: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке количества обновленных строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("посылка с номером %d не найдена", number)
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// Обновляем адрес только если статус "registered"
	query := `UPDATE parcel SET address = ? WHERE number = ? AND status = ?`

	result, err := s.db.Exec(query, address, number, ParcelStatusRegistered)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении адреса: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке количества обновленных строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("посылка с номером %d не найдена или её статус не 'registered'", number)
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	// Удаляем только если статус "registered"
	query := `DELETE FROM parcel WHERE number = ? AND status = ?`

	result, err := s.db.Exec(query, number, ParcelStatusRegistered)
	if err != nil {
		return fmt.Errorf("ошибка при удалении посылки: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке количества удаленных строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("посылка с номером %d не найдена или её статус не 'registered'", number)
	}

	return nil
}
