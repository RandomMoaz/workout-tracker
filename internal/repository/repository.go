// Package repository implements the REPOSITORY pattern: it hides how data is
// stored behind small, focused interfaces. The service layer depends only on
// these interfaces, so the in-memory store here can be replaced by SQLite or
// Postgres later without touching business logic.
//
// The interfaces are deliberately split per entity (INTERFACE SEGREGATION) so
// no consumer depends on methods it never calls.
package repository

import (
	"errors"

	"workout-api/internal/models"
)

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("record not found")

// ExerciseRepository stores exercises.
type ExerciseRepository interface {
	List() []models.Exercise
	Get(id int64) (models.Exercise, error)
	Create(e models.Exercise) models.Exercise
	Update(id int64, e models.Exercise) (models.Exercise, error)
	Delete(id int64) error
}

// WorkoutRepository stores logged workouts.
type WorkoutRepository interface {
	List() []models.Workout
	Get(id int64) (models.Workout, error)
	Create(w models.Workout) models.Workout
	Delete(id int64) error
}

// RoutineRepository stores routines/programs.
type RoutineRepository interface {
	List() []models.Routine
	Get(id int64) (models.Routine, error)
	Create(r models.Routine) models.Routine
	Delete(id int64) error
}

// TimerRepository stores timer presets.
type TimerRepository interface {
	List() []models.TimerPreset
	Get(id int64) (models.TimerPreset, error)
	Create(t models.TimerPreset) models.TimerPreset
	Delete(id int64) error
}

// Repositories aggregates the repositories the application needs, so they can
// be passed around as a single dependency.
type Repositories struct {
	Exercises ExerciseRepository
	Workouts  WorkoutRepository
	Routines  RoutineRepository
	Timers    TimerRepository
}
