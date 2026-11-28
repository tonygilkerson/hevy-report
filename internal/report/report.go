package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/tonygilkerson/hevy-report/internal/hevy"
	// "golang.org/x/tools/go/analysis/passes/nilfunc"
)

const kgToLbs = 2.2046226218

// Units represents the unit system for weight display
type Units string

const (
	UnitsLbs Units = "lbs"
	UnitsKg  Units = "kg"
)

// DetailLevel represents the verbosity level of the report
type DetailLevel string

const (
	DetailList     DetailLevel = "list"
	DetailCompact  DetailLevel = "compact"
	DetailDetailed DetailLevel = "detailed"
	DetailExpanded DetailLevel = "expanded"
)

// Options represents the formatting options for reports
type Options struct {
	// JSON output flag
	JSON bool

	// Units for weight display
	Units Units

	// Detail level for report verbosity
	Detail DetailLevel

	// Pagination
	Page    int
	PageSize  int
	All     bool

	// Writer to write the output to
	Writer io.Writer
}

// FormatRoutines formats routines according to the options
func FormatRoutines(opts Options, routines []hevy.Routine) error {
	if opts.Writer == nil {
		return fmt.Errorf("writer cannot be nil")
	}

	if opts.JSON {
		encoder := json.NewEncoder(opts.Writer)
		encoder.SetIndent("", "  ")
		return encoder.Encode(routines)
	}

	for i, routine := range routines {
		if i > 0 {
			fmt.Fprintln(opts.Writer)
		}
		FormatRoutine(opts, routine)
	}

	return nil
}

// FormatWorkouts formats workouts according to the options
func FormatWorkouts(opts Options, workouts []hevy.Workout) error {
	if opts.Writer == nil {
		return fmt.Errorf("writer cannot be nil")
	}

	if opts.JSON {
		encoder := json.NewEncoder(opts.Writer)
		encoder.SetIndent("", "  ")
		return encoder.Encode(workouts)
	}

	for i, workout := range workouts {
		if i > 0 {
			fmt.Fprintln(opts.Writer)
		}
		FormatWorkout(opts, workout)
	}

	return nil
}

// FormatRoutineHeader formats a routine header according to the options
func FormatRoutineHeader(opts Options, routine hevy.Routine) (string, error) {
	if opts.Writer == nil {
		return "", fmt.Errorf("writer cannot be nil")
	}

	// Check if routine has a folder ID
	if routine.FolderID != nil {
		// We would need to fetch the folder name here in a real implementation
		// For now, just return the title with folder info
		return fmt.Sprintf("%s (folder: <folder_name>)", routine.Title), nil
	} else {
		return routine.Title, nil
	}
}

// FormatWorkoutHeader formats a workout header according to the options
func FormatWorkoutHeader(opts Options, workout hevy.Workout) (string, error) {
	if opts.Writer == nil {
		return "", fmt.Errorf("writer cannot be nil")
	}

	return workout.Title, nil
}

// FormatSet formats a set according to the options
func FormatSet(opts Options, set hevy.Set) (string, error) {
	if opts.Writer == nil {
		return "", fmt.Errorf("writer cannot be nil")
	}

	setLabel := "?"
	if set.Index != nil {
		setLabel = fmt.Sprintf("%d", *set.Index) //non nill default
		if set.Type == "warmup" {
			setLabel = "W"
		}
	}
	
	// Format weight
	weightStr := ""
	if set.WeightKg != nil {
		if opts.Units == UnitsKg {
			weightStr = fmt.Sprintf("%.1f kg", *set.WeightKg)
		} else {
			lbs := *set.WeightKg * kgToLbs
			weightStr = fmt.Sprintf("%.0f lbs", lbs)
		}
	}

	// Format reps
	repsStr := ""
	if set.Reps != nil {
		repsStr = fmt.Sprintf("%d reps", *set.Reps)
	} else {
		repsStr = "... reps"
	}

	// Combine into final string
	return fmt.Sprintf("%s  %s X %s", setLabel, weightStr, repsStr), nil
}

// FormatExercise formats an exercise according to the options
func FormatExercise(opts Options, exercise hevy.Exercise) (string, error) {
	if opts.Writer == nil {
		return "", fmt.Errorf("writer cannot be nil")
	}

	var lines []string
	lines = append(lines, exercise.Title)

	// Add sets based on detail level
	if opts.Detail == DetailDetailed || opts.Detail == DetailExpanded {
		for _, set := range exercise.Set {
			setStr, err := FormatSet(opts, set)
			if err != nil {
				return "", err
			}
			lines = append(lines, "  "+setStr)
		}
	}

	return strings.Join(lines, "\n"), nil
}

// FormatRoutine formats a routine according to the options
func FormatRoutine(opts Options, routine hevy.Routine) error {
	if opts.Writer == nil {
		return fmt.Errorf("writer cannot be nil")
	}

	// Format header
	header, err := FormatRoutineHeader(opts, routine)
	if err != nil {
		return err
	}
	fmt.Fprintln(opts.Writer, header)

	// Handle different detail levels
	switch opts.Detail {
	case DetailList:
		// Header only
		return nil
	case DetailCompact:
		// Header + exercises
		for _, exercise := range routine.Exercises {
			fmt.Fprintf(opts.Writer, "- %s\n", exercise.Title)
		}
		return nil
	case DetailDetailed, DetailExpanded:
		// Detailed format with sets
		for _, exercise := range routine.Exercises {
			// Handle supersets
			indent := "- "
			if exercise.SupersetId != nil && *exercise.SupersetId > 0 {
				indent = "- | "
			}
			fmt.Fprintf(opts.Writer, "%s%s\n", indent, exercise.Title)

			// Add sets if detailed or expanded
			if opts.Detail == DetailDetailed || opts.Detail == DetailExpanded {
				for _, set := range exercise.Set {
					setStr, err := FormatSet(opts, set)
					if err != nil {
						return err
					}
					fmt.Fprintf(opts.Writer, "  %s\n", setStr)
				}
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported detail level: %s", opts.Detail)
	}
}

// FormatWorkout formats a workout according to the options
func FormatWorkout(opts Options, workout hevy.Workout) error {
	if opts.Writer == nil {
		return fmt.Errorf("writer cannot be nil")
	}

	// Format header
	header, err := FormatWorkoutHeader(opts, workout)
	if err != nil {
		return err
	}
	fmt.Fprintln(opts.Writer, header)

	// Handle different detail levels
	switch opts.Detail {
	case DetailList:
		// Header only
		return nil
	case DetailCompact:
		// Header + exercises
		for _, exercise := range workout.Exercises {
			fmt.Fprintf(opts.Writer, "- %s\n", exercise.Title)
		}
		return nil
	case DetailDetailed, DetailExpanded:
		// Detailed format with sets
		for _, exercise := range workout.Exercises {
			// Handle supersets
			indent := "- "
			if exercise.SupersetId != nil && *exercise.SupersetId > 0   {
				indent = "- | "
			}
			fmt.Fprintf(opts.Writer, "%s%s\n", indent, exercise.Title)

			// Add sets if detailed or expanded
			if opts.Detail == DetailDetailed || opts.Detail == DetailExpanded {
				for _, set := range exercise.Set {
					setStr, err := FormatSet(opts, set)
					if err != nil {
						return err
					}
					fmt.Fprintf(opts.Writer, "  %s\n", setStr)
				}
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported detail level: %s", opts.Detail)
	}
}