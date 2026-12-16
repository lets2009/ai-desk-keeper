// AI Remote Keeper (command: remotekeeper) keeps AI coding agents' Remote Control hosts running on your
// machine, so you can drive them from the vendors' own apps.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/check"
	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/proc"
	"github.com/lets2009/ai-remote-keeper/internal/service"
	"github.com/lets2009/ai-remote-keeper/internal/state"
	"github.com/lets2009/ai-remote-keeper/internal/supervisor"
)

var version = "0.1.0-dev"

const usage = `AI Remote Keeper (remotekeeper) - keep Remote Control hosts running

Usage:
  remotekeeper init                 write a sample config
  remotekeeper check                check CLIs, sign-in and folders
  remotekeeper run                  supervise all instances (foreground)
  remotekeeper status               show what the supervisor is doing
  remotekeeper logs <name>          print the last lines of an instance log
  remotekeeper service install      write a user service (systemd / launchd / Task Scheduler)
  remotekeeper version

Common flags:
  --config <path>   config file (default %s)
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, usage, config.DefaultPath())
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	if moved, err := config.MigrateLegacy(); moved {
		fmt.Fprintf(os.Stderr, "copied settings from the old name (deskkeeper or machiuke) to %s\n", config.DefaultPath())
	} else if err != nil {
		fmt.Fprintln(os.Stderr, "remotekeeper: could not copy old settings:", err)
	}
	var err error
	code := 0
	switch cmd {
	case "init":
		err = cmdInit(args)
	case "check":
		code, err = cmdCheck(args)
	case "run":
		err = cmdRun(args)
	case "status":
		err = cmdStatus(args)
	case "logs":
		err = cmdLogs(args)
	case "service":
		err = cmdService(args)
	case "version", "--version", "-v":
		fmt.Println("AI Remote Keeper (remotekeeper)", version)
	case "help", "--help", "-h":
		fmt.Printf(usage, config.DefaultPath())
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		fmt.Fprintf(os.Stderr, usage, config.DefaultPath())
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "remotekeeper:", err)
		os.Exit(1)
	}
	os.Exit(code)
}

func flags(name string, args []string) (*flag.FlagSet, *string) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	cfg := fs.String("config", config.DefaultPath(), "config file")
	_ = args
	return fs, cfg
}

func cmdInit(args []string) error {
	fs, cfgPath := flags("init", args)
	force := fs.Bool("force", false, "overwrite an existing config")
	_ = fs.Parse(args)
	if _, err := os.Stat(*cfgPath); err == nil && !*force {
		return fmt.Errorf("%s already exists (use --force to overwrite)", *cfgPath)
	}
	if err := os.MkdirAll(filepath.Dir(*cfgPath), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(*cfgPath, []byte(config.Sample), 0o600); err != nil {
		return err
	}
	fmt.Printf("wrote %s\nedit it, then run `remotekeeper check`\n", *cfgPath)
	return nil
}

func cmdCheck(args []string) (int, error) {
	fs, cfgPath := flags("check", args)
	_ = fs.Parse(args)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return 1, err
	}
	fmt.Printf("config %s: %d instance(s)\n", *cfgPath, len(cfg.Instances))
	n := check.Run(context.Background(), cfg, os.Stdout)
	if n > 0 {
		fmt.Printf("\n%d problem(s) found\n", n)
		return 1, nil
	}
	fmt.Println("\nall good")
	return 0, nil
}

func cmdRun(args []string) error {
	fs, cfgPath := flags("run", args)
	logPath := fs.String("log", "", "also write the supervisor log to this file")
	_ = fs.Parse(args)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	var out io.Writer = os.Stderr
	if *logPath != "" {
		if err := os.MkdirAll(filepath.Dir(*logPath), 0o700); err != nil {
			return err
		}
		f, err := os.OpenFile(*logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return err
		}
		defer f.Close()
		out = io.MultiWriter(os.Stderr, f)
	}
	logger := log.New(out, "remotekeeper ", log.LstdFlags)
	sup, err := supervisor.New(cfg, config.StateDir(), logger)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.Printf("started (config %s, state %s)", *cfgPath, config.StateDir())
	return sup.Run(ctx)
}

func cmdStatus(args []string) error {
	fs, _ := flags("status", args)
	_ = fs.Parse(args)
	f, err := state.Read(config.StateDir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("no state yet: is `remotekeeper run` running?")
		}
		return err
	}
	alive := proc.Alive(f.SupervisorPID)
	if alive {
		fmt.Printf("supervisor: running (pid %d, since %s)\n\n", f.SupervisorPID, f.StartedAt.Format("2006-01-02 15:04"))
	} else {
		fmt.Printf("supervisor: NOT running (last seen %s)\n\n", f.UpdatedAt.Format("2006-01-02 15:04"))
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tAGENT\tSTATUS\tSESSIONS\tUP\tRESTARTS\tDETAIL")
	for _, in := range f.Sorted() {
		st := in.Status
		if !alive && st != state.Disabled {
			st = "unknown"
		}
		up := "-"
		if in.PID > 0 && !in.StartedAt.IsZero() {
			up = since(in.StartedAt)
		}
		detail := in.Dir
		switch {
		case in.Hint != "":
			detail = in.Hint
		case in.LastError != "" && (st == state.Error || st == state.Backoff):
			detail = in.LastError
		}
		if !in.NextRetryAt.IsZero() && (st == state.Error || st == state.Backoff) {
			detail += " (retry in " + time.Until(in.NextRetryAt).Round(time.Second).String() + ")"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%d\t%s\n", in.Name, in.Agent, st, dash(in.Capacity), up, in.Restarts, detail)
	}
	return tw.Flush()
}

func cmdLogs(args []string) error {
	fs, _ := flags("logs", args)
	n := fs.Int("n", 40, "number of lines")
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage: remotekeeper logs [-n 40] <name>")
	}
	b, err := os.ReadFile(supervisor.LogPath(config.StateDir(), fs.Arg(0)))
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > *n {
		lines = lines[len(lines)-*n:]
	}
	fmt.Println(strings.Join(lines, "\n"))
	return nil
}

func cmdService(args []string) error {
	if len(args) < 1 || args[0] != "install" {
		return errors.New("usage: remotekeeper service install [--config path]")
	}
	fs, cfgPath := flags("service", args[1:])
	_ = fs.Parse(args[1:])
	abs, err := filepath.Abs(*cfgPath)
	if err != nil {
		return err
	}
	if _, err := config.Load(abs); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	res, err := service.Install(exe, abs, config.StateDir())
	if err != nil {
		return err
	}
	fmt.Printf("wrote %s\nto enable it, run:\n", res.Path)
	for _, l := range res.Next {
		fmt.Println("  " + l)
	}
	return nil
}

func since(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
