// Package service is the SERVICE LAYER: it holds business logic and validation,
// sitting between the HTTP handlers and the repositories. Handlers stay thin
// (parse request, call service, write response) and all rules live in one place.
//
// Dependencies (repositories, the 1RM strategy, the event publisher) are passed
// in via the constructor — DEPENDENCY INJECTION — which keeps the service easy
// to test with fakes.
package service

import (
	"fmt"
	"sort"

	"workout-api/internal/events"
	"workout-api/internal/models"
	"workout-api/internal/onerm"
	"workout-api/internal/repository"
)

// ValidationError signals bad input. Handlers map it to HTTP 400.
type ValidationError struct{ Msg string }

func (e ValidationError) Error() string { return e.Msg }

func invalid(format string, a ...any) error {
	return ValidationError{Msg: fmt.Sprintf(format, a...)}
}

// Service bundles business logic and its injected dependencies.
type Service struct {
	repos   *repository.Repositories
	formula onerm.Formula
	events  *events.Publisher
}

// New constructs a Service.
func New(repos *repository.Repositories, formula onerm.Formula, pub *events.Publisher) *Service {
	return &Service{repos: repos, formula: formula, events: pub}
}

// --- Exercises ---

func (s *Service) ListExercises() []models.Exercise           { return s.repos.Exercises.List() }
func (s *Service) GetExercise(id int64) (models.Exercise, error) { return s.repos.Exercises.Get(id) }

func (s *Service) CreateExercise(e models.Exercise) (models.Exercise, error) {
	if e.Name == "" {
		return models.Exercise{}, invalid("name is required")
	}
	return s.repos.Exercises.Create(e), nil
}

func (s *Service) UpdateExercise(id int64, e models.Exercise) (models.Exercise, error) {
	if e.Name == "" {
		return models.Exercise{}, invalid("name is required")
	}
	return s.repos.Exercises.Update(id, e)
}

func (s *Service) DeleteExercise(id int64) error { return s.repos.Exercises.Delete(id) }

// --- Workouts ---

func (s *Service) ListWorkouts() []models.Workout            { return s.repos.Workouts.List() }
func (s *Service) GetWorkout(id int64) (models.Workout, error) { return s.repos.Workouts.Get(id) }
func (s *Service) DeleteWorkout(id int64) error              { return s.repos.Workouts.Delete(id) }

// LogWorkout validates the workout, persists it, then detects personal records
// and publishes events. PR detection compares this session's best estimated
// 1RM (via the configured strategy) against the best of all prior sessions.
func (s *Service) LogWorkout(w models.Workout) (models.Workout, error) {
	if len(w.Sets) == 0 {
		return models.Workout{}, invalid("a workout needs at least one set")
	}
	for _, set := range w.Sets {
		if _, err := s.repos.Exercises.Get(set.ExerciseID); err != nil {
			return models.Workout{}, invalid("set references unknown exercise_id %d", set.ExerciseID)
		}
		if set.Reps <= 0 {
			return models.Workout{}, invalid("reps must be positive")
		}
		if set.Weight < 0 {
			return models.Workout{}, invalid("weight cannot be negative")
		}
	}

	// Snapshot prior bests BEFORE saving, so the new workout isn't counted.
	priorBest := s.bestByExercise(s.repos.Workouts.List())

	created := s.repos.Workouts.Create(w)
	s.events.Publish(events.Event{Type: events.WorkoutLogged, Workout: created})

	// Emit a PR event for each exercise that beat its previous best.
	for exID, best := range s.bestByExercise([]models.Workout{created}) {
		if best > priorBest[exID] {
			ex, _ := s.repos.Exercises.Get(exID)
			s.events.Publish(events.Event{
				Type:    events.PersonalRecord,
				Workout: created,
				Message: fmt.Sprintf("%s — new estimated 1RM %.1f (%s)", ex.Name, best, s.formula.Name()),
			})
		}
	}
	return created, nil
}

// bestByExercise returns the best estimated 1RM per exercise across workouts,
// using the injected strategy.
func (s *Service) bestByExercise(ws []models.Workout) map[int64]float64 {
	best := make(map[int64]float64)
	for _, w := range ws {
		for _, set := range w.Sets {
			if e := s.formula.Estimate(set.Weight, set.Reps); e > best[set.ExerciseID] {
				best[set.ExerciseID] = e
			}
		}
	}
	return best
}

// --- Routines ---

func (s *Service) ListRoutines() []models.Routine            { return s.repos.Routines.List() }
func (s *Service) GetRoutine(id int64) (models.Routine, error) { return s.repos.Routines.Get(id) }
func (s *Service) DeleteRoutine(id int64) error              { return s.repos.Routines.Delete(id) }

func (s *Service) CreateRoutine(r models.Routine) (models.Routine, error) {
	if r.Name == "" {
		return models.Routine{}, invalid("name is required")
	}
	for _, item := range r.Items {
		if _, err := s.repos.Exercises.Get(item.ExerciseID); err != nil {
			return models.Routine{}, invalid("item references unknown exercise_id %d", item.ExerciseID)
		}
	}
	return s.repos.Routines.Create(r), nil
}

// --- Timers ---

func (s *Service) ListTimers() []models.TimerPreset            { return s.repos.Timers.List() }
func (s *Service) GetTimer(id int64) (models.TimerPreset, error) { return s.repos.Timers.Get(id) }
func (s *Service) DeleteTimer(id int64) error                  { return s.repos.Timers.Delete(id) }

func (s *Service) CreateTimer(t models.TimerPreset) (models.TimerPreset, error) {
	if t.Name == "" || t.WorkSeconds <= 0 || t.Rounds <= 0 {
		return models.TimerPreset{}, invalid("name, positive work_seconds and rounds are required")
	}
	return s.repos.Timers.Create(t), nil
}

// --- Stats ---

// VolumePoint is total training volume for one day (chart-ready).
type VolumePoint struct {
	Date   string  `json:"date"`
	Volume float64 `json:"volume"`
}

// VolumeStats returns daily training volume across all workouts, oldest first.
func (s *Service) VolumeStats() []VolumePoint {
	byDay := make(map[string]float64)
	for _, w := range s.repos.Workouts.List() {
		day := w.Date.Format("2006-01-02")
		for _, set := range w.Sets {
			byDay[day] += float64(set.Reps) * set.Weight
		}
	}
	points := make([]VolumePoint, 0, len(byDay))
	for day, vol := range byDay {
		points = append(points, VolumePoint{Date: day, Volume: vol})
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Date < points[j].Date })
	return points
}

// ExerciseStat summarises progress for a single exercise.
type ExerciseStat struct {
	ExerciseID   int64   `json:"exercise_id"`
	ExerciseName string  `json:"exercise_name"`
	Formula      string  `json:"formula"`
	TotalSets    int     `json:"total_sets"`
	TotalReps    int     `json:"total_reps"`
	MaxWeight    float64 `json:"max_weight"`
	Estimated1RM float64 `json:"estimated_1rm"`
}

// ExerciseStats computes personal records for one exercise using the strategy.
func (s *Service) ExerciseStats(id int64) (ExerciseStat, error) {
	ex, err := s.repos.Exercises.Get(id)
	if err != nil {
		return ExerciseStat{}, err
	}
	stat := ExerciseStat{ExerciseID: ex.ID, ExerciseName: ex.Name, Formula: s.formula.Name()}
	for _, w := range s.repos.Workouts.List() {
		for _, set := range w.Sets {
			if set.ExerciseID != id {
				continue
			}
			stat.TotalSets++
			stat.TotalReps += set.Reps
			if set.Weight > stat.MaxWeight {
				stat.MaxWeight = set.Weight
			}
			if e := s.formula.Estimate(set.Weight, set.Reps); e > stat.Estimated1RM {
				stat.Estimated1RM = e
			}
		}
	}
	return stat, nil
}
