package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonygilkerson/hevy-report/internal/hevy"
)

// baseRoutine creates a base routine for testing
func baseRoutine() hevy.Routine {

	return hevy.Routine{
		ID:        "routine1",
		Title:     "Upper Body",
		FolderID:  nil,
		UpdatedAt: time.Time{},
		CreatedAt: time.Time{},
		Exercises: []hevy.Exercise{
			{
				Index:      intPtr(0),
				Title:      "Bench Press",
				Notes:      "",
				SupersetId: nil,
				Set: []hevy.Set{
					{
						Index:           intPtr(1),
						WeightKg:        float64Ptr(135),
						Reps:            intPtr(10),
						DistanceMeters:  nil,
						DurationSeconds: nil,
						CustomMetric:    nil,
					},
					{
						Index:           intPtr(2),
						WeightKg:        float64Ptr(135),
						Reps:            intPtr(10),
						DistanceMeters:  nil,
						DurationSeconds: nil,
						CustomMetric:    nil,
					},
				},
			},
		},
	}
}

// baseWorkout creates a base workout for testing
func baseWorkout() hevy.Workout {
	idx := 1
	return hevy.Workout{
		ID:          "workout1",
		Title:       "Morning Workout",
		RoutineID:   nil,
		Description: nil,
		StartTime:   time.Time{},
		EndTime:     time.Time{},
		UpdatedAt:   time.Time{},
		CreatedAt:   time.Time{},
		Media:       []any{},
		Exercises: []hevy.Exercise{
			{
				Index:      &idx,
				Title:      "Squats",
				Notes:      "",
				SupersetId: nil,
				Set: []hevy.Set{
					{
						Index:           intPtr(1),
						WeightKg:        float64Ptr(135),
						Reps:            intPtr(10),
						DistanceMeters:  nil,
						DurationSeconds: nil,
						CustomMetric:    nil,
					},
				},
			},
		},
	}
}

// float64Ptr returns a pointer to a float64
func float64Ptr(v float64) *float64 {
	return &v
}

// intPtr returns a pointer to an int
func intPtr(v int) *int {
	return &v
}

func TestFormatRoutinesErr(t *testing.T) {
	tests := []struct {
		name     string
		opts     Options
		routines []hevy.Routine
		wantErr  bool
	}{
		{
			name: "JSON output with valid routines",
			opts: Options{
				JSON:   true,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			routines: []hevy.Routine{baseRoutine()},
			wantErr:  false,
		},
		{
			name: "Text output with valid routines",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			routines: []hevy.Routine{baseRoutine()},
			wantErr:  false,
		},
		{
			name: "Nil writer error",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: nil,
			},
			routines: []hevy.Routine{baseRoutine()},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := FormatRoutines(tt.opts, tt.routines)

			if tt.wantErr {
				// Error case: we expect a non-nil error and stop here.
				if err == nil {
					t.Error("FormatRoutines() error = nil, want non-nil error")
				}
				return
			}

			// Success case: we expect no error and non-empty buffer output.
			if err != nil {
				t.Fatalf("FormatRoutines() unexpected error = %v", err)
			}

			buf, ok := tt.opts.Writer.(*bytes.Buffer)
			if !ok {
				t.Fatalf("expected *bytes.Buffer writer, got %T", tt.opts.Writer)
			}

			if buf.Len() == 0 {
				t.Error("FormatRoutines() produced no output")
			}
		})
	}

}

func TestFormatWorkouts(t *testing.T) {
	tests := []struct {
		name     string
		opts     Options
		workouts []hevy.Workout
		wantErr  bool
	}{
		{
			name: "JSON output with valid workouts",
			opts: Options{
				JSON:   true,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			workouts: []hevy.Workout{baseWorkout()},
			wantErr:  false,
		},
		{
			name: "Text output with valid workouts",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			workouts: []hevy.Workout{baseWorkout()},
			wantErr:  false,
		},
		{
			name: "Nil writer error",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: nil,
			},
			workouts: []hevy.Workout{baseWorkout()},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := FormatWorkouts(tt.opts, tt.workouts)

			if tt.wantErr {
				// Error case: we expect a non-nil error and stop here.
				if err == nil {
					t.Error("FormatWorkouts() error = nil, want non-nil error")
				}
				return
			}

			// Success case: we expect no error and non-empty buffer output.
			if err != nil {
				t.Fatalf("FormatWorkouts() unexpected error = %v", err)
			}

			buf, ok := tt.opts.Writer.(*bytes.Buffer)
			if !ok {
				t.Fatalf("expected *bytes.Buffer writer, got %T", tt.opts.Writer)
			}

			if buf.Len() == 0 {
				t.Error("FormatWorkouts() produced no output")
			}
		})
	}

}

func TestFormatRoutine(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		routine hevy.Routine
		wantErr bool
	}{
		{
			name: "JSON output with valid routine",
			opts: Options{
				JSON:   true,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			routine: baseRoutine(),
			wantErr: false,
		},
		{
			name: "Nil writer error",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: nil,
			},
			routine: baseRoutine(),
			wantErr: true,
		},
		{
			name: "List detail level",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailList,
				Writer: &bytes.Buffer{},
			},
			routine: baseRoutine(),
			wantErr: false,
		},
		{
			name: "Compact detail level",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailCompact,
				Writer: &bytes.Buffer{},
			},
			routine: baseRoutine(),
			wantErr: false,
		},
		{
			name: "Detailed detail level",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			routine: baseRoutine(),
			wantErr: false,
		},
		{
			name: "Expanded detail level",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailExpanded,
				Writer: &bytes.Buffer{},
			},
			routine: baseRoutine(),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := FormatRoutine(tt.opts, tt.routine)

			if tt.wantErr {
				// Error case: we expect a non-nil error and stop here.
				if err == nil {
					t.Error("FormatRoutine() error = nil, want non-nil error")
				}
				return
			}

			// Success case: we expect no error and non-empty buffer output.
			if err != nil {
				t.Fatalf("FormatRoutine() unexpected error = %v", err)
			}

			buf, ok := tt.opts.Writer.(*bytes.Buffer)
			if !ok {
				t.Fatalf("expected *bytes.Buffer writer, got %T", tt.opts.Writer)
			}

			if buf.Len() == 0 {
				t.Error("FormatRoutine() produced no output")
			}
		})
	}

}

func TestFormatWorkout(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		workout hevy.Workout
		wantErr bool
	}{
		{
			name: "JSON output with valid workout",
			opts: Options{
				JSON:   true,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			workout: baseWorkout(),
			wantErr: false,
		},
		{
			name: "Nil writer error",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: nil,
			},
			workout: baseWorkout(),
			wantErr: true,
		},
		{
			name: "List detail level",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailList,
				Writer: &bytes.Buffer{},
			},
			workout: baseWorkout(),
			wantErr: false,
		},
		{
			name: "Compact detail level",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailCompact,
				Writer: &bytes.Buffer{},
			},
			workout: baseWorkout(),
			wantErr: false,
		},
		{
			name: "Detailed detail level",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			workout: baseWorkout(),
			wantErr: false,
		},
		{
			name: "Expanded detail level",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailExpanded,
				Writer: &bytes.Buffer{},
			},
			workout: baseWorkout(),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := FormatWorkout(tt.opts, tt.workout)

			if tt.wantErr {
				// Error case: we expect a non-nil error and stop here.
				if err == nil {
					t.Error("FormatWorkout() error = nil, want non-nil error")
				}
				return
			}

			// Success case: we expect no error and non-empty buffer output.
			if err != nil {
				t.Fatalf("FormatWorkout() unexpected error = %v", err)
			}

			buf, ok := tt.opts.Writer.(*bytes.Buffer)
			if !ok {
				t.Fatalf("expected *bytes.Buffer writer, got %T", tt.opts.Writer)
			}

			if buf.Len() == 0 {
				t.Error("FormatWorkout() produced no output")
			}
		})
	}

}

func TestFormatRoutinesJSON(t *testing.T) {
	routine := baseRoutine()
	routines := []hevy.Routine{routine}

	buf := &bytes.Buffer{}
	opts := Options{
		JSON:   true,
		Units:  UnitsLbs,
		Detail: DetailDetailed,
		Writer: buf,
	}

	err := FormatRoutines(opts, routines)
	if err != nil {
		t.Fatalf("FormatRoutines() error = %v", err)
	}

	// Parse the JSON output to verify it's valid
	var parsedRoutines []hevy.Routine
	err = json.Unmarshal(buf.Bytes(), &parsedRoutines)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if len(parsedRoutines) != 1 {
		t.Errorf("Expected 1 routine, got %d", len(parsedRoutines))
	}

	if parsedRoutines[0].Title != routine.Title {
		t.Errorf("Expected title %s, got %s", routine.Title, parsedRoutines[0].Title)
	}
}

func TestFormatWorkoutsJSON(t *testing.T) {
	workout := baseWorkout()
	workouts := []hevy.Workout{workout}

	buf := &bytes.Buffer{}
	opts := Options{
		JSON:   true,
		Units:  UnitsLbs,
		Detail: DetailDetailed,
		Writer: buf,
	}

	err := FormatWorkouts(opts, workouts)
	if err != nil {
		t.Fatalf("FormatWorkouts() error = %v", err)
	}

	// Parse the JSON output to verify it's valid
	var parsedWorkouts []hevy.Workout
	err = json.Unmarshal(buf.Bytes(), &parsedWorkouts)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if len(parsedWorkouts) != 1 {
		t.Errorf("Expected 1 workout, got %d", len(parsedWorkouts))
	}

	if parsedWorkouts[0].Title != workout.Title {
		t.Errorf("Expected title %s, got %s", workout.Title, parsedWorkouts[0].Title)
	}
}

func TestFormatRoutineHeader(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		routine hevy.Routine
		want    string
		wantErr bool
	}{
		{
			name: "Routine with folder ID",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			routine: hevy.Routine{
				ID:        "routine1",
				Title:     "Upper Body",
				FolderID:  intPtr(1),
				UpdatedAt: time.Time{},
				CreatedAt: time.Time{},
				Exercises: []hevy.Exercise{},
			},
			want:    "Upper Body (folder: <folder_name>)",
			wantErr: false,
		},
		{
			name: "Routine without folder ID",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			routine: hevy.Routine{
				ID:        "routine1",
				Title:     "Upper Body",
				FolderID:  nil,
				UpdatedAt: time.Time{},
				CreatedAt: time.Time{},
				Exercises: []hevy.Exercise{},
			},
			want:    "Upper Body",
			wantErr: false,
		},
		{
			name: "Nil writer error",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: nil,
			},
			routine: hevy.Routine{
				ID:        "routine1",
				Title:     "Upper Body",
				FolderID:  nil,
				UpdatedAt: time.Time{},
				CreatedAt: time.Time{},
				Exercises: []hevy.Exercise{},
			},
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FormatRoutineHeader(tt.opts, tt.routine)

			if tt.wantErr {
				// Error case: we expect a non-nil error and stop here.
				if err == nil {
					t.Error("FormatRoutineHeader() error = nil, want non-nil error")
				}
				return
			}

			// Success case: we expect no error and non-empty buffer output.
			if err != nil {
				t.Fatalf("FormatRoutineHeader() unexpected error = %v", err)
			}

			if got != tt.want {
				t.Errorf("FormatRoutineHeader() = %v, want %v", got, tt.want)
			}
		})
	}

}

func TestFormatWorkoutHeader(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		workout hevy.Workout
		want    string
		wantErr bool
	}{
		{
			name: "Workout header",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			workout: hevy.Workout{
				ID:          "workout1",
				Title:       "Morning Workout",
				RoutineID:   nil,
				Description: nil,
				StartTime:   time.Time{},
				EndTime:     time.Time{},
				UpdatedAt:   time.Time{},
				CreatedAt:   time.Time{},
				Media:       []any{},
				Exercises:   []hevy.Exercise{},
			},
			want:    "Morning Workout",
			wantErr: false,
		},
		{
			name: "Nil writer error",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: nil,
			},
			workout: hevy.Workout{
				ID:          "workout1",
				Title:       "Morning Workout",
				RoutineID:   nil,
				Description: nil,
				StartTime:   time.Time{},
				EndTime:     time.Time{},
				UpdatedAt:   time.Time{},
				CreatedAt:   time.Time{},
				Media:       []any{},
				Exercises:   []hevy.Exercise{},
			},
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FormatWorkoutHeader(tt.opts, tt.workout)

			if tt.wantErr {
				// Error case: we expect a non-nil error and stop here.
				if err == nil {
					t.Error("FormatWorkoutHeader() error = nil, want non-nil error")
				}
				return
			}

			// Success case: we expect no error and non-empty buffer output.
			if err != nil {
				t.Fatalf("FormatWorkoutHeader() unexpected error = %v", err)
			}

			if got != tt.want {
				t.Errorf("FormatWorkoutHeader() = %v, want %v", got, tt.want)
			}
		})
	}

}

func TestFormatSet(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		set     hevy.Set
		want    string
		wantErr bool
	}{
		{
			name: "Set with weight and reps",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			set: hevy.Set{
				Index:           intPtr(1),
				WeightKg:        float64Ptr(60),
				Reps:            intPtr(10),
				DistanceMeters:  nil,
				DurationSeconds: nil,
				CustomMetric:    nil,
			},
			want:    "1  132 lbs X 10 reps",
			wantErr: false,
		},
		{
			name: "Set with weight in kg",
			opts: Options{
				JSON:   false,
				Units:  UnitsKg,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			set: hevy.Set{
				Index:           intPtr(1),
				WeightKg:        float64Ptr(61.2),
				Reps:            intPtr(10),
				DistanceMeters:  nil,
				DurationSeconds: nil,
				CustomMetric:    nil,
			},
			want:    "1  61.2 kg X 10 reps",
			wantErr: false,
		},
		{
			name: "Set with null reps",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			set: hevy.Set{
				Index:           intPtr(1),
				WeightKg:        float64Ptr(60),
				Reps:            nil,
				DistanceMeters:  nil,
				DurationSeconds: nil,
				CustomMetric:    nil,
			},
			want:    "1  132 lbs X ... reps",
			wantErr: false,
		},
		{
			name: "Nil writer error",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: nil,
			},
			set: hevy.Set{
				Index:           intPtr(1),
				WeightKg:        float64Ptr(135),
				Reps:            intPtr(10),
				DistanceMeters:  nil,
				DurationSeconds: nil,
				CustomMetric:    nil,
			},
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FormatSet(tt.opts, tt.set)

			if tt.wantErr {
				// Error case: we expect a non-nil error and stop here.
				if err == nil {
					t.Error("FormatSet() error = nil, want non-nil error")
				}
				return
			}

			// Success case: we expect no error and non-empty buffer output.
			if err != nil {
				t.Fatalf("FormatSet() unexpected error = %v", err)
			}

			if got != tt.want {
				t.Errorf("FormatSet() = %v, want %v", got, tt.want)
			}
		})
	}

}

func TestFormatExercise(t *testing.T) {

	tests := []struct {
		name     string
		opts     Options
		exercise hevy.Exercise
		want     string
		wantErr  bool
	}{
		{
			name: "Exercise with sets",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			exercise: hevy.Exercise{
				Index:      intPtr(1),
				Title:      "Bench Press",
				Notes:      "",
				SupersetId: nil,
				Set: []hevy.Set{
					{
						Index:           intPtr(1),
						WeightKg:        float64Ptr(60),
						Reps:            intPtr(10),
						DistanceMeters:  nil,
						DurationSeconds: nil,
						CustomMetric:    nil,
					},
				},
			},
			want:    "Bench Press\n  1  132 lbs X 10 reps",
			wantErr: false,
		},
		{
			name: "Nil writer error",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: nil,
			},
			exercise: hevy.Exercise{
				Index:      intPtr(1),
				Title:      "Bench Press Modified",
				Notes:      "",
				SupersetId: nil,
				Set: []hevy.Set{
					{
						Index:           intPtr(1),
						WeightKg:        float64Ptr(135),
						Reps:            intPtr(10),
						DistanceMeters:  nil,
						DurationSeconds: nil,
						CustomMetric:    nil,
					},
				},
			},
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FormatExercise(tt.opts, tt.exercise)

			if tt.wantErr {
				// Error case: we expect a non-nil error and stop here.
				if err == nil {
					t.Error("FormatExercise() error = nil, want non-nil error")
				}
				return
			}

			// Success case: we expect no error and non-empty buffer output.
			if err != nil {
				t.Fatalf("FormatExercise() unexpected error = %v", err)
			}

			if got != tt.want {
				t.Errorf("FormatExercise() = %v, want %v", got, tt.want)
			}
		})
	}

}

func TestDetailLevels(t *testing.T) {
	routine := baseRoutine()
	buf := &bytes.Buffer{}

	// Test different detail levels
	detailLevels := []DetailLevel{DetailList, DetailCompact, DetailDetailed, DetailExpanded}

	for _, detail := range detailLevels {
		t.Run(fmt.Sprintf("DetailLevel_%s", detail), func(t *testing.T) {
			opts := Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: detail,
				Writer: buf,
			}

			err := FormatRoutine(opts, routine)
			if err != nil {
				t.Errorf("FormatRoutine() error = %v", err)
			}

			if buf.Len() == 0 {
				t.Error("FormatRoutine() produced no output")
			}

			buf.Reset()
		})
	}
}

func TestUnitConversions(t *testing.T) {
	routine := baseRoutine()
	buf := &bytes.Buffer{}

	// Test lbs unit
	optsLbs := Options{
		JSON:   false,
		Units:  UnitsLbs,
		Detail: DetailDetailed,
		Writer: buf,
	}

	err := FormatRoutine(optsLbs, routine)
	if err != nil {
		t.Errorf("FormatRoutine() error = %v", err)
	}

	// Check that lbs are in the output
	output := buf.String()
	if !strings.Contains(output, "lbs") {
		t.Error("Expected lbs in output")
	}

	buf.Reset()

	// Test kg unit
	optsKg := Options{
		JSON:   false,
		Units:  UnitsKg,
		Detail: DetailDetailed,
		Writer: buf,
	}

	err = FormatRoutine(optsKg, routine)
	if err != nil {
		t.Errorf("FormatRoutine() error = %v", err)
	}

	// Check that kg are in the output
	output = buf.String()
	if !strings.Contains(output, "kg") {
		t.Error("Expected kg in output")
	}
}

func TestFormatRoutines(t *testing.T) {
	tests := []struct {
		name     string
		opts     Options
		routines []hevy.Routine
		want     string
		wantErr  bool
	}{
		{
			name: "Text output with single routine",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			routines: []hevy.Routine{baseRoutine()},
			want: "Upper Body\n" +
				"- Bench Press\n" +
				"  1  298 lbs X 10 reps\n" +
				"  2  298 lbs X 10 reps\n",
			wantErr: false,
		},
		{
			name: "Text output with multiple routines",
			opts: Options{
				JSON:   false,
				Units:  UnitsLbs,
				Detail: DetailDetailed,
				Writer: &bytes.Buffer{},
			},
			routines: []hevy.Routine{baseRoutine(), baseRoutine()},
			want: 
			  "Upper Body\n" +
				"- Bench Press\n" +
				"  1  298 lbs X 10 reps\n" +
				"  2  298 lbs X 10 reps\n" +
				"\n" +
				"Upper Body\n" +
				"- Bench Press\n" +
				"  1  298 lbs X 10 reps\n" +
				"  2  298 lbs X 10 reps\n",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := FormatRoutines(tt.opts, tt.routines)

			if tt.wantErr {
				if err == nil {
					t.Error("FormatRoutines() error = nil, want non-nil error")
				}
				return
			}

			if err != nil {
				t.Fatalf("FormatRoutines() unexpected error = %v", err)
			}

			buf, ok := tt.opts.Writer.(*bytes.Buffer)
			if !ok {
				t.Fatalf("expected *bytes.Buffer writer, got %T", tt.opts.Writer)
			}

			got := buf.String()
			if got != tt.want {
				t.Errorf("FormatRoutines() = %q, want %q", got, tt.want)
			}
		})
	}
}
