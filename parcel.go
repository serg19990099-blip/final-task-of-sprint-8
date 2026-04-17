package main

import (
	"database/sql"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// добавляем новую строку в таблицу parcel
	result, err := s.db.Exec(
		`INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)`,
		p.Client,
		p.Status,
		p.Address,
		p.CreatedAt,
	)
	if err != nil {
		// если INSERT завершился с ошибкой, возвращаем её выше
		return 0, err
	}

	// получаем идентификатор только что добавленной записи
	id, err := result.LastInsertId()
	if err != nil {
		// если не удалось получить id, тоже возвращаем ошибку
		return 0, err
	}
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	p := Parcel{}

	// запрашиваем одну строку по номеру посылки
	row := s.db.QueryRow(
		`SELECT number, client, status, address, created_at FROM parcel WHERE number = ?`,
		number,
	)

	// считываем значения колонок в поля структуры Parcel
	err := row.Scan(
		&p.Number,
		&p.Client,
		&p.Status,
		&p.Address,
		&p.CreatedAt,
	)
	if err != nil {
		return p, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client

	// заполните срез Parcel данными из таблицы
	var res []Parcel
	rows, err := s.db.Query(
		`SELECT number, client, status, address, created_at FROM parcel WHERE client = ?`,
		client,
	)
	if err != nil {
		return res, err
	}
	defer rows.Close()

	// перебираем все строки результата
	for rows.Next() {
		var p Parcel

		// считываем данные текущей строки в структуру
		err = rows.Scan(
			&p.Number,
			&p.Client,
			&p.Status,
			&p.Address,
			&p.CreatedAt,
		)
		if err != nil {
			// если не удалось считать строку, возвращаем ошибку
			return res, err
		}

		// добавляем прочитанную посылку в итоговый срез
		res = append(res, p)
	}

	// проверяем, не возникла ли ошибка во время обхода rows
	if err = rows.Err(); err != nil {
		return res, err
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel

	// обновляем поле status у посылки с указанным номером
	_, err := s.db.Exec(
		`UPDATE parcel SET status = ? WHERE number = ?`,
		status,
		number,
	)

	return err
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel

	// обновляем адрес только у той посылки,
	// которая находится в статусе registered
	_, err := s.db.Exec(
		`UPDATE parcel SET address = ? WHERE number = ? AND status = ?`,
		address,
		number,
		ParcelStatusRegistered,
	)

	return err
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel

	// удаляем посылку только если её статус registered
	_, err := s.db.Exec(
		`DELETE FROM parcel WHERE number = ? AND status = ?`,
		number,
		ParcelStatusRegistered,
	)

	return err
}
