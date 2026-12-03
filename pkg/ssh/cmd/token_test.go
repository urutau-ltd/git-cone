package cmd

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/matryer/is"
	"github.com/urutau-ltd/git-cone/pkg/backend"
)

func runToken(t *testing.T, ctx context.Context, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	c := TokenCommand()
	var outBuf, errBuf bytes.Buffer
	c.SetOut(&outBuf)
	c.SetErr(&errBuf)
	c.SetArgs(args)
	err = c.ExecuteContext(ctx)
	return outBuf.String(), errBuf.String(), err
}

func TestTokenRevokeAllRequiresConfirmation(t *testing.T) {
	is := is.New(t)
	ctx, _ := newSettingsTestContext(t)

	_, _, err := runToken(t, ctx, "create", "ci")
	is.NoErr(err)

	_, _, err = runToken(t, ctx, "revoke-all")
	is.True(err != nil)
	is.True(strings.Contains(err.Error(), "--yes"))
}

func TestTokenRevokeAll(t *testing.T) {
	is := is.New(t)
	ctx, _ := newSettingsTestContext(t)

	_, _, err := runToken(t, ctx, "create", "ci")
	is.NoErr(err)

	_, stderr, err := runToken(t, ctx, "revoke-all", "--yes")
	is.NoErr(err)
	is.True(strings.Contains(stderr, "Revoked 1 access token(s)"))

	stdout, _, err := runToken(t, ctx, "list")
	is.NoErr(err)
	is.True(strings.Contains(stdout, "No tokens found"))
}

func TestTokenListShowsLastUsed(t *testing.T) {
	is := is.New(t)
	ctx, _ := newSettingsTestContext(t)

	stdout, _, err := runToken(t, ctx, "create", "ci")
	is.NoErr(err)
	token := strings.TrimSpace(stdout)

	be := backend.FromContext(ctx)
	_, err = be.UserByAccessToken(ctx, token)
	is.NoErr(err)

	stdout, _, err = runToken(t, ctx, "list")
	is.NoErr(err)
	is.True(strings.Contains(stdout, "Last Used"))
}
