package db

import (
	"context"
	"simplebank/util"
	"testing"

	"github.com/stretchr/testify/require"
)

func createRandomEntry(t *testing.T, id int64) Entry {
	arg := CreateEntryParams{
		AccountID: id,
		Amount:    util.RandomMoney(),
	}
	created, err := testQueries.CreateEntry(context.Background(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, created)

	require.Equal(t, arg.AccountID, created.AccountID)
	require.Equal(t, arg.Amount, created.Amount)

	require.NotZero(t, created.ID)
	require.NotZero(t, created.CreatedAt)
	return created
}

func TesetCreateEntry(t *testing.T) {
	createRandomEntry(t, util.RandomInt(1, 41))
}

func TestGetEntry(t *testing.T) {
	account := createRandomAccount(t)
	entry := createRandomEntry(t, account.ID)
	got, err := testQueries.GetEntry(context.Background(), entry.ID)
	require.NoError(t, err)
	require.NotEmpty(t, got)

	require.Equal(t, entry.ID, got.ID)
	require.Equal(t, entry.AccountID, got.AccountID)
	require.Equal(t, entry.Amount, got.Amount)
	require.WithinDuration(t, entry.CreatedAt.Time, got.CreatedAt.Time, 0)
}

func TestList(t *testing.T) {
	account := createRandomAccount(t)
	for range 10 {
		createRandomEntry(t, account.ID)
	}
	arg := ListEntriesParams{
		AccountID: account.ID,
		Limit:     5,
		Offset:    5,
	}
	got, err := testQueries.ListEntries(context.Background(), arg)
	require.NoError(t, err)
	require.Len(t, got, 5)

	for _, e := range got {
		require.NotEmpty(t, e)
	}
}
