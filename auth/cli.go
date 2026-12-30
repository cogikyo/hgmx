package auth

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/cli"
	"github.com/cogikyo/hgmx/internal/webhost"
	"github.com/cogikyo/hgmx/pg"
)

const usage = "usage: auth link|reset [--origin URL] <email|username> | auth bind|check|revoke --origin URL <owner-email>"

// Command takes the arguments after "auth" and needs no [Host.Layout].
//
// Link and reset take an email or existing username.
// They require --origin only with multiple hosts.
// An unknown email creates a user; an unknown username is an error.
// Both print a secret, one-use, 30-minute link identifying the user by ID.
// Reset first revokes keys, sessions, codes and links and unlinks Google.
//
// Bind, check and revoke require --origin and that host's owner email.
// Every host must use [Operator] with [Host.Owners].
// Bind and revoke read a trusted JSON registration from standard input.
// Check writes JSON status to out even when the owner has no passkey.
func Command(ctx context.Context, db *gorm.DB, c Config, args []string, out io.Writer) error {
	if len(args) == 0 {
		return cli.Usage(usage)
	}
	flags := flag.NewFlagSet("auth "+args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	raw := flags.String("origin", "", "target host origin")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 1 {
		return cli.Usage(usage)
	}
	hosts, rp, err := c.check()
	if err != nil {
		return err
	}
	who := flags.Arg(0)
	email, ok := parseEmail(who)
	switch args[0] {
	case "bind", "check", "revoke":
		h := hosts[*raw]
		if h == nil || !ok {
			return cli.Usage(usage)
		}
		if _, found := unowned(hosts); found || !h.owners.has(email) {
			return errors.New("auth: shared passkeys require an owner email and every host in Operator mode with Owners")
		}
		return bindingCommand(db.WithContext(ctx), args[0], email, rp, os.Stdin, out)
	case "link", "reset":
	default:
		return cli.Usage(usage)
	}
	h, err := target(hosts, *raw)
	if err != nil {
		return err
	}
	var want *pg.ID
	if !ok {
		name := strings.TrimSpace(who)
		var u User
		res := db.WithContext(ctx).Raw("SELECT "+userColumns+` FROM auth_users WHERE lower(username COLLATE "C") = ?`, foldASCII(name)).Scan(&u)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("auth: no user has the email or username %q", who)
		}
		email, want = u.Email, &u.ID
	}
	kind := operatorLink
	if args[0] == "reset" {
		kind = resetLink
	}
	t, u, err := issueLink(ctx, db, c.Key, h, email, want, kind)
	if errors.Is(err, errDenied) {
		return fmt.Errorf("auth: %s may not sign in to %s", who, h.origin)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s/auth/link#%s\nThe link signs %s in once and expires in 30 minutes.\n", h.origin, t, u.name())
	return err
}

func target(hosts map[string]*host, raw string) (*host, error) {
	if raw == "" {
		if len(hosts) == 1 {
			for _, h := range hosts {
				return h, nil
			}
		}
		return nil, cli.Usage("auth: --origin is required; one of %s", strings.Join(slices.Sorted(maps.Keys(hosts)), ", "))
	}
	origin, _, err := webhost.Parse(raw)
	if err != nil {
		return nil, cli.Usage("auth: --origin: %w", err)
	}
	if h, ok := hosts[origin]; ok {
		return h, nil
	}
	return nil, cli.Usage("auth: %s is not a configured host; one of %s", raw, strings.Join(slices.Sorted(maps.Keys(hosts)), ", "))
}
