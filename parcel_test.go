package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func newTestParcelStore(t *testing.T) ParcelStore {
	t.Helper()

	path := filepath.Join(t.TempDir(), "tracker.db")
	data, err := os.ReadFile("tracker.db")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0600))

	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	_, err = db.Exec("DELETE FROM parcel")
	require.NoError(t, err)
	return NewParcelStore(db)
}

// getTestParcel возвращает тестовую посылку.
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки.
func TestAddGetDelete(t *testing.T) {
	store := newTestParcelStore(t)
	parcel := getTestParcel()

	number, err := store.Add(parcel)
	require.NoError(t, err)
	require.Positive(t, number)
	parcel.Number = number

	stored, err := store.Get(number)
	require.NoError(t, err)
	require.Equal(t, parcel, stored)

	require.NoError(t, store.Delete(number))
	_, err = store.Get(number)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

// TestSetAddress проверяет обновление адреса.
func TestSetAddress(t *testing.T) {
	store := newTestParcelStore(t)
	parcel := getTestParcel()

	number, err := store.Add(parcel)
	require.NoError(t, err)
	require.Positive(t, number)

	newAddress := "new test address"
	require.NoError(t, store.SetAddress(number, newAddress))

	stored, err := store.Get(number)
	require.NoError(t, err)
	require.Equal(t, newAddress, stored.Address)
}

// TestSetStatus проверяет обновление статуса.
func TestSetStatus(t *testing.T) {
	store := newTestParcelStore(t)
	number, err := store.Add(getTestParcel())
	require.NoError(t, err)
	require.Positive(t, number)

	for _, status := range []string{ParcelStatusSent, ParcelStatusDelivered} {
		require.NoError(t, store.SetStatus(number, status))
		stored, err := store.Get(number)
		require.NoError(t, err)
		require.Equal(t, status, stored.Status)
	}
}

// TestGetByClient проверяет фильтрацию посылок по клиенту.
func TestGetByClient(t *testing.T) {
	store := newTestParcelStore(t)
	const client = 123

	parcels := []Parcel{getTestParcel(), getTestParcel(), getTestParcel()}
	for i := range parcels {
		parcels[i].Client = client
		number, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.Positive(t, number)
		parcels[i].Number = number
	}

	other := getTestParcel()
	other.Client = client + 1
	_, err := store.Add(other)
	require.NoError(t, err)

	stored, err := store.GetByClient(client)
	require.NoError(t, err)
	require.ElementsMatch(t, parcels, stored)

	stored, err = store.GetByClient(client + 2)
	require.NoError(t, err)
	require.Empty(t, stored)
}

func TestParcelChangesRequireRegisteredStatus(t *testing.T) {
	for _, status := range []string{ParcelStatusSent, ParcelStatusDelivered} {
		t.Run(status, func(t *testing.T) {
			store := newTestParcelStore(t)
			parcel := getTestParcel()
			parcel.Status = status

			number, err := store.Add(parcel)
			require.NoError(t, err)
			parcel.Number = number

			require.NoError(t, store.SetAddress(number, "new test address"))
			require.NoError(t, store.Delete(number))

			stored, err := store.Get(number)
			require.NoError(t, err)
			require.Equal(t, parcel, stored)
		})
	}
}
