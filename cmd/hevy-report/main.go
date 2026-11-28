package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/tonygilkerson/hevy-report/internal/hevy"
	"github.com/tonygilkerson/hevy-report/internal/report"
)

func main() {
	ctx := context.Background()

	client, err := hevy.NewClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating Hevy client: %v\n", err)
		os.Exit(1)
	}

	args := os.Args[1:]
	if len(args) == 0 {
		printUsage(os.Stderr)
		os.Exit(1)
	}

	switch args[0] {
	case "routines":
		if err := runRoutines(ctx, client, args[1:]); err != nil {
			if !errors.Is(err, flag.ErrHelp) {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
			os.Exit(1)
		}
	case "workouts":
		if err := runWorkouts(ctx, client, args[1:]); err != nil {
			if !errors.Is(err, flag.ErrHelp) {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage(os.Stdout)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", args[0])
		printUsage(os.Stderr)
		os.Exit(1)
	}
}

func printUsage(w *os.File) {
	fmt.Fprintln(w, "Usage: hevy-report <command> [flags]")
	fmt.Fprintln(w, "Commands: routines, workouts")
}

func defaultOptions() report.Options {
	return report.Options{
		JSON:     false,
		Units:    report.UnitsLbs,
		Detail:   report.DetailDetailed,
		Page:     1,
		PageSize: 10,
		All:      false,
		Writer:   os.Stdout,
	}
}

func parseSubcommandFlags(name string, args []string) (report.Options, []string, error) {
	opts := defaultOptions()
	units := string(opts.Units)
	detail := string(opts.Detail)

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.BoolVar(&opts.JSON, "json", opts.JSON, "Output results as JSON")
	fs.StringVar(&units, "units", units, "Weight units (lbs or kg)")
	fs.StringVar(&detail, "detail", detail, "Detail level (list, compact, detailed, expanded)")
	fs.IntVar(&opts.Page, "page", opts.Page, "Page number to fetch")
	fs.IntVar(&opts.PageSize, "page-size", opts.PageSize, "Number of items per page")
	fs.BoolVar(&opts.All, "all", opts.All, "Fetch all pages")

	if err := fs.Parse(args); err != nil {
		return opts, nil, err
	}

	switch report.Units(units) {
	case report.UnitsLbs, report.UnitsKg:
		opts.Units = report.Units(units)
	default:
		return opts, nil, fmt.Errorf("--units must be 'lbs' or 'kg', got %q", units)
	}

	switch report.DetailLevel(detail) {
	case report.DetailList, report.DetailCompact, report.DetailDetailed, report.DetailExpanded:
		opts.Detail = report.DetailLevel(detail)
	default:
		return opts, nil, fmt.Errorf("--detail must be 'list', 'compact', 'detailed', or 'expanded', got %q", detail)
	}

	if opts.Page < 1 {
		return opts, nil, fmt.Errorf("--page must be greater than or equal to 1, got %d", opts.Page)
	}
	if opts.PageSize < 1 {
		return opts, nil, fmt.Errorf("--page-size must be greater than or equal to 1, got %d", opts.PageSize)
	}

	return opts, fs.Args(), nil
}

func runRoutines(ctx context.Context, client *hevy.Client, args []string) error {
	opts, _, err := parseSubcommandFlags("routines", args)
	if err != nil {
		return err
	}

	var routines []hevy.Routine
	if opts.All {
		routines, err = fetchAllPages(ctx, opts.Page, opts.PageSize, func(page, pageSize int) ([]hevy.Routine, int, error) {
			resp, err := client.GetRoutines(page, pageSize)
			if err != nil {
				return nil, 0, err
			}
			return resp.Routines, resp.PageCount, nil
		})
		if err != nil {
			return fmt.Errorf("fetching routines: %w", err)
		}
	} else {
		resp, err := client.GetRoutines(opts.Page, opts.PageSize)
		if err != nil {
			return fmt.Errorf("fetching routines: %w", err)
		}
		routines = resp.Routines
	}

	if err := report.FormatRoutines(opts, routines); err != nil {
		return fmt.Errorf("formatting routines: %w", err)
	}
	return nil
}

func runWorkouts(ctx context.Context, client *hevy.Client, args []string) error {
	opts, posArgs, err := parseSubcommandFlags("workouts", args)
	if err != nil {
		return err
	}

	if len(posArgs) > 0 {
		workoutID := posArgs[0]
		workout, err := client.GetWorkout(workoutID)
		if err != nil {
			return fmt.Errorf("fetching workout %s: %w", workoutID, err)
		}
		if err := report.FormatWorkout(opts, *workout); err != nil {
			return fmt.Errorf("formatting workout: %w", err)
		}
		return nil
	}

	var workouts []hevy.Workout
	if opts.All {
		workouts, err = fetchAllPages(ctx, opts.Page, opts.PageSize, func(page, pageSize int) ([]hevy.Workout, int, error) {
			resp, err := client.GetWorkouts(page, pageSize)
			if err != nil {
				return nil, 0, err
			}
			return resp.Workouts, resp.PageCount, nil
		})
		if err != nil {
			return fmt.Errorf("fetching workouts: %w", err)
		}
	} else {
		resp, err := client.GetWorkouts(opts.Page, opts.PageSize)
		if err != nil {
			return fmt.Errorf("fetching workouts: %w", err)
		}
		workouts = resp.Workouts
	}

	if err := report.FormatWorkouts(opts, workouts); err != nil {
		return fmt.Errorf("formatting workouts: %w", err)
	}
	return nil
}

func fetchAllPages[T any](
	ctx context.Context,
	startPage, pageSize int,
	fetchPage func(page, pageSize int) (items []T, pageCount int, err error),
) ([]T, error) {
	var all []T
	page := startPage

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		items, pageCount, err := fetchPage(page, pageSize)
		if err != nil {
			return nil, err
		}

		all = append(all, items...)

		if page >= pageCount {
			break
		}
		page++
	}

	return all, nil
}