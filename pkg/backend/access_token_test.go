package backend

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/matryer/is"
	"github.com/urutau-ltd/git-cone/pkg/proto"
)

func TestAccessTokenLastUsed(t *testing.T) {
	is := is.New(t)
	be, _ := newTestBackend(t)
	ctx := context.Background()

	user, err := be.CreateUser(ctx, "alice", proto.UserOptions{})
	is.NoErr(err)

	raw, err := be.CreateAccessToken(ctx, user, "ci", time.Time{})
	is.NoErr(err)

	tokens, err := be.ListAccessTokens(ctx, user)
	is.NoErr(err)
	is.Equal(len(tokens), 1)
	is.True(tokens[0].LastUsedAt.IsZero())

	got, err := be.UserByAccessToken(ctx, raw)
	is.NoErr(err)
	is.Equal(got.Username(), "alice")

	tokens, err = be.ListAccessTokens(ctx, user)
	is.NoErr(err)
	is.Equal(len(tokens), 1)
	is.True(!tokens[0].LastUsedAt.IsZero())
}

func TestExpiredAccessTokenDoesNotUpdateLastUsed(t *testing.T) {
	is := is.New(t)
	be, _ := newTestBackend(t)
	ctx := context.Background()

	user, err := be.CreateUser(ctx, "alice", proto.UserOptions{})
	is.NoErr(err)

	raw, err := be.CreateAccessToken(ctx, user, "expired", time.Now().Add(-time.Hour))
	is.NoErr(err)

	_, err = be.UserByAccessToken(ctx, raw)
	is.True(errors.Is(err, proto.ErrTokenExpired))

	tokens, err := be.ListAccessTokens(ctx, user)
	is.NoErr(err)
	is.Equal(len(tokens), 1)
	is.True(tokens[0].LastUsedAt.IsZero())
}

func TestRevokeAllAccessTokens(t *testing.T) {
	is := is.New(t)
	be, _ := newTestBackend(t)
	ctx := context.Background()

	alice, err := be.CreateUser(ctx, "alice", proto.UserOptions{})
	is.NoErr(err)
	bob, err := be.CreateUser(ctx, "bob", proto.UserOptions{})
	is.NoErr(err)

	for _, name := range []string{"alice-one", "alice-two"} {
		_, err = be.CreateAccessToken(ctx, alice, name, time.Time{})
		is.NoErr(err)
	}
	_, err = be.CreateAccessToken(ctx, bob, "bob-one", time.Time{})
	is.NoErr(err)

	revoked, err := be.RevokeAllAccessTokens(ctx, alice)
	is.NoErr(err)
	is.Equal(revoked, int64(2))

	tokens, err := be.ListAccessTokens(ctx, alice)
	is.NoErr(err)
	is.Equal(len(tokens), 0)

	tokens, err = be.ListAccessTokens(ctx, bob)
	is.NoErr(err)
	is.Equal(len(tokens), 1)
	is.Equal(tokens[0].Name, "bob-one")
}
