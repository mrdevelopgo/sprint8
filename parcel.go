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
	// реализуем добавление строки в таблицу parcel
	query := `INSERT INTO parcel (client, status, address, created_at) 
	          VALUES (?, ?, ?, ?)`

	result, err := s.db.Exec(query, p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, fmt.Errorf("ошибка при добавлении посылки: %w", err)
	}

	// получаем идентификатор последней добавленной записи
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ошибка при получении ID: %w", err)
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуем чтение строки по заданному number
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
	// реализуем чтение строк из таблицы parcel по заданному client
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
	// реализуем обновление статуса в таблице parcel
	query := `UPDATE parcel SET status = ? WHERE number = ?`

	result, err := s.db.Exec(query, status, number)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении статуса: %w", err)
	}

	// проверяем, была ли обновлена хотя бы одна строка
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
	// реализуем обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered

	// сначала проверяем статус посылки
	parcel, err := s.Get(number)
	if err != nil {
		return fmt.Errorf("ошибка при получении посылки: %w", err)
	}

	// проверяем, что статус "registered"
	if parcel.Status != ParcelStatusRegistered {
		return fmt.Errorf("нельзя изменить адрес: посылка в статусе '%s', требуется статус '%s'",
			parcel.Status, ParcelStatusRegistered)
	}

	// обновляем адрес
	query := `UPDATE parcel SET address = ? WHERE number = ?`

	result, err := s.db.Exec(query, address, number)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении адреса: %w", err)
	}

	// проверяем, была ли обновлена хотя бы одна строка
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке количества обновленных строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("посылка с номером %d не найдена", number)
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуем удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered

	// сначала проверяем статус посылки
	parcel, err := s.Get(number)
	if err != nil {
		return fmt.Errorf("ошибка при получении посылки: %w", err)
	}

	// проверяем, что статус "registered"
	if parcel.Status != ParcelStatusRegistered {
		return fmt.Errorf("нельзя удалить посылку: посылка в статусе '%s', требуется статус '%s'",
			parcel.Status, ParcelStatusRegistered)
	}

	// удаляем посылку
	query := `DELETE FROM parcel WHERE number = ?`

	result, err := s.db.Exec(query, number)
	if err != nil {
		return fmt.Errorf("ошибка при удалении посылки: %w", err)
	}

	// проверяем, была ли удалена хотя бы одна строка
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке количества удаленных строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("посылка с номером %d не найдена", number)
	}

	return nil
}
