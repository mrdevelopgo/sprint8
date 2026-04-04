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
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", "file:test.db?mode=memory&cache=shared")
	require.NoError(t, err, "не удалось открыть тестовую БД")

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

	_, err = db.Exec("DELETE FROM parcel")
	require.NoError(t, err, "не удалось очистить таблицу")

	return db
}

func TestAddGetDelete(t *testing.T) {
	db := setupTestDB(t)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// get
	got, err := store.Get(id)
	require.NoError(t, err)

	// сравниваем всю структуру, подставляя полученный номер
	expected := parcel
	expected.Number = got.Number
	assert.Equal(t, expected, got)

	// delete
	err = store.Delete(id)
	require.NoError(t, err)

	// проверяем, что посылка удалена
	_, err = store.Get(id)
	assert.Error(t, err)
}

func TestSetAddress(t *testing.T) {
	db := setupTestDB(t)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, newAddress, got.Address)
	assert.Equal(t, ParcelStatusRegistered, got.Status)
}

func TestSetStatus(t *testing.T) {
	db := setupTestDB(t)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	newStatus := ParcelStatusSent
	err = store.SetStatus(id, newStatus)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, newStatus, got.Status)
}

func TestGetByClient(t *testing.T) {
	db := setupTestDB(t)
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	for i := range parcels {
		parcels[i].Client = client
	}

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	// get by client
	stored, err := store.GetByClient(client)
	require.NoError(t, err)
	assert.Len(t, stored, len(parcels))

	// check
	for _, p := range stored {
		expected, ok := parcelMap[p.Number]
		assert.True(t, ok, "посылка %d не найдена", p.Number)
		assert.Equal(t, expected, p)
	}
}
