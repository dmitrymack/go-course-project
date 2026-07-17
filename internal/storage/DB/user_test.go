package storage

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateUser(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("INSERT INTO users").
		WithArgs("dmitry", []byte("hash")).
		WillReturnRows(
			pgxmock.NewRows([]string{"id"}).
				AddRow(int64(15)),
		)

	user, err := p.CreateUser(context.Background(), "dmitry", []byte("hash"))

	require.NoError(t, err)
	assert.Equal(t, int64(15), user.ID)
	assert.Equal(t, "dmitry", user.Login)
	assert.Equal(t, []byte("hash"), user.PasswordHash)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateUserDuplicate(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("INSERT INTO users").
		WithArgs("dmitry", []byte("hash")).
		WillReturnError(&pgconn.PgError{
			Code: pgerrcode.UniqueViolation,
		})

	_, err := p.CreateUser(context.Background(), "dmitry", []byte("hash"))

	require.ErrorIs(t, err, ErrLoginExist)
}

func TestCreateUserError(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("INSERT INTO users").
		WillReturnError(errors.New("db"))

	_, err := p.CreateUser(context.Background(), "dmitry", []byte("hash"))

	require.Error(t, err)
}

func TestGetUserByLogin(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("SELECT id, password").
		WithArgs("dmitry").
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "password"}).
				AddRow(int64(5), "hash"),
		)

	user, err := p.GetUserByLogin(context.Background(), "dmitry")

	require.NoError(t, err)
	assert.Equal(t, int64(5), user.ID)
	assert.Equal(t, []byte("hash"), user.PasswordHash)
}

func TestGetUserByLoginNotFound(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("SELECT id, password").
		WithArgs("dmitry").
		WillReturnError(pgx.ErrNoRows)

	_, err := p.GetUserByLogin(context.Background(), "dmitry")

	require.ErrorIs(t, err, ErrBadCredentials)
}

func TestGetUserByLoginError(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("SELECT id, password").
		WillReturnError(errors.New("db"))

	_, err := p.GetUserByLogin(context.Background(), "dmitry")

	require.Error(t, err)
}
