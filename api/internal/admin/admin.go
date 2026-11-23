// Package admin holds the operator commands. They run as a one-shot process
// against the same database, not as HTTP routes, so takedown stays off the
// public attack surface.
package admin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/diyoanggara/shortie/api/internal/db/sqlcgen"
	"github.com/diyoanggara/shortie/api/internal/links"
)

// Deps is what a command needs. Out is an io.Writer so tests can read the
// printed report.
type Deps struct {
	Queries *sqlcgen.Queries
	Links   *links.Service
	Out     io.Writer
}

const usage = `usage:
  shortie admin disable <slug>     disable a link and evict it from the cache
  shortie admin reconcile <slug>   recompute click_count from the clicks table
  shortie admin reports            list unresolved abuse reports
`

// Run dispatches one operator command.
func Run(ctx context.Context, args []string, deps Deps) error {
	if len(args) == 0 {
		return fmt.Errorf("admin: missing subcommand\n%s", usage)
	}

	switch args[0] {
	case "disable":
		return disable(ctx, args[1:], deps)
	case "reconcile":
		return reconcile(ctx, args[1:], deps)
	case "reports":
		return reports(ctx, deps)
	case "help", "-h", "--help":
		_, err := io.WriteString(deps.Out, usage)
		return err
	default:
		return fmt.Errorf("admin: unknown subcommand %q\n%s", args[0], usage)
	}
}

func disable(ctx context.Context, args []string, deps Deps) error {
	slug, err := oneArg("disable", args)
	if err != nil {
		return err
	}
	if err := deps.Links.Disable(ctx, slug); err != nil {
		if errors.Is(err, links.ErrNotFound) {
			return fmt.Errorf("admin: no link with slug %q", slug)
		}
		return err
	}
	_, err = fmt.Fprintf(deps.Out, "disabled %s\n", slug)
	return err
}

func reconcile(ctx context.Context, args []string, deps Deps) error {
	slug, err := oneArg("reconcile", args)
	if err != nil {
		return err
	}
	count, err := deps.Queries.ReconcileClickCount(ctx, slug)
	if err != nil {
		return fmt.Errorf("admin: reconcile %q: %w (does the link exist?)", slug, err)
	}
	_, err = fmt.Fprintf(deps.Out, "%s: click_count=%d\n", slug, count)
	return err
}

func reports(ctx context.Context, deps Deps) error {
	rows, err := deps.Queries.ListOpenReports(ctx, 100)
	if err != nil {
		return fmt.Errorf("admin: list reports: %w", err)
	}
	if len(rows) == 0 {
		_, err := io.WriteString(deps.Out, "no open reports\n")
		return err
	}

	w := tabwriter.NewWriter(deps.Out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "CREATED\tSLUG\tREPORTER\tREASON")
	for _, row := range rows {
		reporter := "-"
		if row.ReporterEmail != nil {
			reporter = *row.ReporterEmail
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", row.CreatedAt.UTC().Format(time.DateOnly), row.Slug, reporter, oneLine(row.Reason))
	}
	return w.Flush()
}

// oneLine keeps a pasted multi-line reason from breaking the table.
func oneLine(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' {
			r = ' '
		}
		out = append(out, r)
	}
	return string(out)
}

func oneArg(command string, args []string) (string, error) {
	if len(args) != 1 || args[0] == "" {
		return "", fmt.Errorf("admin: %s needs exactly one slug\n%s", command, usage)
	}
	return args[0], nil
}
