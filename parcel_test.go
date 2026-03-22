package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// setupTestDB создает подключение к тестовой БД
func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", "file:test.db?mode=memory&cache=shared")
	require.NoError(t, err, "не удалось открыть тестовую БД")

	// создаем таблицу parcel
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS parcel (
		number INTEGER PRIMARY KEY AUTOINCREMENT,
		client INTEGER NOT NULL,
		status TEXT NOT NULL,
		address TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	`
	_, err = db.Exec(createTableSQL)
	require.NoError(t, err, "не удалось создать таблицу")

	// очищаем таблицу перед каждым тестом
	_, err = db.Exec("DELETE FROM parcel")
	require.NoError(t, err, "не удалось очистить таблицу")

	return db
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db := setupTestDB(t)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err, "ошибка при добавлении посылки")
	require.NotZero(t, id, "идентификатор посылки не должен быть нулевым")

	// get
	gotParcel, err := store.Get(id)
	require.NoError(t, err, "ошибка при получении посылки")

	// проверяем, что значения всех полей совпадают
	assert.Equal(t, id, gotParcel.Number, "номер посылки не совпадает")
	assert.Equal(t, parcel.Client, gotParcel.Client, "клиент не совпадает")
	assert.Equal(t, parcel.Status, gotParcel.Status, "статус не совпадает")
	assert.Equal(t, parcel.Address, gotParcel.Address, "адрес не совпадает")
	assert.Equal(t, parcel.CreatedAt, gotParcel.CreatedAt, "дата создания не совпадает")

	// delete
	err = store.Delete(id)
	require.NoError(t, err, "ошибка при удалении посылки")

	// проверяем, что посылку больше нельзя получить из БД
	_, err = store.Get(id)
	assert.Error(t, err, "должна быть ошибка при получении удаленной посылки")
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db := setupTestDB(t)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err, "ошибка при добавлении посылки")
	require.NotZero(t, id, "идентификатор посылки не должен быть нулевым")

	// set address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err, "ошибка при обновлении адреса")

	// check
	gotParcel, err := store.Get(id)
	require.NoError(t, err, "ошибка при получении посылки")
	assert.Equal(t, newAddress, gotParcel.Address, "адрес не обновился")
	assert.Equal(t, ParcelStatusRegistered, gotParcel.Status, "статус не должен измениться")
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db := setupTestDB(t)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err, "ошибка при добавлении посылки")
	require.NotZero(t, id, "идентификатор посылки не должен быть нулевым")

	// set status
	newStatus := ParcelStatusSent
	err = store.SetStatus(id, newStatus)
	require.NoError(t, err, "ошибка при обновлении статуса")

	// check
	gotParcel, err := store.Get(id)
	require.NoError(t, err, "ошибка при получении посылки")
	assert.Equal(t, newStatus, gotParcel.Status, "статус не обновился")
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db := setupTestDB(t)
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err, "ошибка при добавлении посылки")
		require.NotZero(t, id, "идентификатор посылки не должен быть нулевым")

		// обновляем идентификатор добавленной посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err, "ошибка при получении посылок по клиенту")

	// проверяем количество полученных посылок
	assert.Len(t, storedParcels, len(parcels), "количество полученных посылок не совпадает с добавленными")

	// check
	for _, parcel := range storedParcels {
		// проверяем, что посылка есть в parcelMap
		expectedParcel, exists := parcelMap[parcel.Number]
		assert.True(t, exists, "посылка с номером %d не найдена в ожидаемых", parcel.Number)

		// проверяем, что значения полей заполнены верно
		assert.Equal(t, expectedParcel.Client, parcel.Client, "клиент не совпадает для посылки %d", parcel.Number)
		assert.Equal(t, expectedParcel.Status, parcel.Status, "статус не совпадает для посылки %d", parcel.Number)
		assert.Equal(t, expectedParcel.Address, parcel.Address, "адрес не совпадает для посылки %d", parcel.Number)
		assert.Equal(t, expectedParcel.CreatedAt, parcel.CreatedAt, "дата создания не совпадает для посылки %d", parcel.Number)
	}
}
