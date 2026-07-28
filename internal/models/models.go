// Package models defines the core domain types for the workout API.
package models

import "time"

// Exercise is a movement you can perform, e.g. "Bench Press".
type Exercise struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"` // e.g. "chest", "back", "legs", "cardio"
	Type     string `json:"type"`     // "strength" or "cardio"
}

// Set is a single set performed against an exercise during a workout.
type Set struct {
	ExerciseID int64   `json:"exercise_id"`
	Reps       int     `json:"reps"`
	Weight     float64 `json:"weight"`
	RPE        float64 `json:"rpe,omitempty"`
}

// Workout is a single logged training session made up of many sets.
type Workout struct {
	ID    int64     `json:"id"`
	Date  time.Time `json:"date"`
	Notes string    `json:"notes,omitempty"`
	Sets  []Set     `json:"sets"`
}

// RoutineItem is a planned exercise inside a routine/program template.
type RoutineItem struct {
	ExerciseID int64 `json:"exercise_id"`
	TargetSets int   `json:"target_sets"`
	TargetReps int   `json:"target_reps"`
}

// Routine is a reusable plan/program, e.g. "Push Day A".
type Routine struct {
	ID          int64         `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description,omitempty"`
	Items       []RoutineItem `json:"items"`
}

// TimerPreset describes an interval timer, e.g. Tabata or a rest timer.
type TimerPreset struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	WorkSeconds int    `json:"work_seconds"`
	RestSeconds int    `json:"rest_seconds"`
	Rounds      int    `json:"rounds"`
}
