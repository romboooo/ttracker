package tracker

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/romboooo/ttracker/hyprland"
	"github.com/romboooo/ttracker/storage"
)

type eventMessage struct {
	line   string
	closed bool
	err    error
}

type sessionSaver interface {
	SaveSession(context.Context, Session) error
}

type activeClassReader func() (string, error)

func Run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	idleSignals := make(chan os.Signal, 2)
	signal.Notify(idleSignals, syscall.SIGUSR1, syscall.SIGUSR2)
	defer signal.Stop(idleSignals)

	store, err := storage.Connect()
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer store.Close()
	if ctx.Err() != nil {
		return nil
	}

	conn, err := hyprland.ConnectEvents()
	if err != nil {
		return err
	}
	defer conn.Close()
	if ctx.Err() != nil {
		return nil
	}
	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	lastActiveClass, err := hyprland.GetActiveClass()
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("get active window from Hyprland: %w", err)
	}
	if ctx.Err() != nil {
		return nil
	}

	events := make(chan eventMessage, 1)
	go readEventStream(ctx, conn, events)
	return trackEvents(ctx, events, idleSignals, store, fileActiveStatus{}, lastActiveClass, hyprland.GetActiveClass, time.Now)
}

func readEventStream(ctx context.Context, reader io.Reader, events chan<- eventMessage) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		select {
		case events <- eventMessage{line: scanner.Text()}:
		case <-ctx.Done():
			return
		}
	}

	select {
	case events <- eventMessage{closed: true, err: scanner.Err()}:
	case <-ctx.Done():
	}
}

func trackEvents(
	ctx context.Context,
	events <-chan eventMessage,
	idleSignals <-chan os.Signal,
	store sessionSaver,
	status activeStatusWriter,
	initialClass string,
	readActiveClass activeClassReader,
	now func() time.Time,
) error {
	lastActiveClass := initialClass
	intervalStart := now()
	paused := false
	if err := status.Set(lastActiveClass, intervalStart); err != nil {
		return fmt.Errorf("write active session status: %w", err)
	}
	defer func() {
		_ = status.Clear()
	}()

	for {
		select {
		case <-ctx.Done():
			if paused {
				return nil
			}
			finalCtx, cancel := context.WithTimeout(context.Background(), time.Second)
			err := saveSession(finalCtx, store, lastActiveClass, intervalStart, now())
			cancel()
			if err != nil {
				return fmt.Errorf("save final session after shutdown: %w", err)
			}
			return nil

		case sig := <-idleSignals:
			switch sig {
			case syscall.SIGUSR1:
				if paused {
					continue
				}
				if err := saveSession(ctx, store, lastActiveClass, intervalStart, now()); err != nil {
					return fmt.Errorf("save session before pause: %w", err)
				}
				if err := status.Clear(); err != nil {
					return fmt.Errorf("clear active session status before pause: %w", err)
				}
				lastActiveClass = ""
				paused = true

			case syscall.SIGUSR2:
				if !paused {
					continue
				}
				class, err := readActiveClass()
				if err != nil {
					return fmt.Errorf("get active window after resume: %w", err)
				}
				lastActiveClass = class
				intervalStart = now()
				if err := status.Set(lastActiveClass, intervalStart); err != nil {
					return fmt.Errorf("write active session status after resume: %w", err)
				}
				paused = false
			}

		case event := <-events:
			if event.closed {
				if ctx.Err() != nil {
					continue
				}
				if event.err != nil {
					return fmt.Errorf("read Hyprland event socket: %w", event.err)
				}
				return errors.New("Hyprland event stream closed unexpectedly")
			}
			if paused {
				continue
			}

			class, ok := hyprland.ParseActiveWindow(event.line)
			if !ok || class == lastActiveClass {
				continue
			}

			nowAtChange := now()
			if err := saveSession(ctx, store, lastActiveClass, intervalStart, nowAtChange); err != nil {
				return fmt.Errorf("save session after window change: %w", err)
			}
			lastActiveClass = class
			intervalStart = nowAtChange
			if err := status.Set(lastActiveClass, intervalStart); err != nil {
				return fmt.Errorf("write active session status after window change: %w", err)
			}
		}
	}
}

func saveSession(ctx context.Context, store sessionSaver, class string, start, end time.Time) error {
	if class == "" || !end.After(start) {
		return nil
	}

	session := Session{Class: class, StartTime: start, EndTime: end}
	if err := store.SaveSession(ctx, session); err != nil {
		return err
	}
	PrintSession(session)
	return nil
}
