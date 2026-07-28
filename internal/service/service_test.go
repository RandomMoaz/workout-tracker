package service_test

import (
	"testing"

	"workout-api/internal/events"
	"workout-api/internal/models"
	"workout-api/internal/onerm"
	"workout-api/internal/repository"
	"workout-api/internal/service"
)

// newTestService wires a real in-memory repo, a chosen strategy, and a
// publisher that records PR events, then seeds one exercise (id 1).
func newTestService(t *testing.T, formula onerm.Formula) (*service.Service, *[]events.Event) {
	t.Helper()
	repos, err := repository.New(repository.BackendMemory)
	if err != nil {
		t.Fatalf("repo init: %v", err)
	}
	repos.Exercises.Create(models.Exercise{Name: "Back Squat", Category: "legs", Type: "strength"})

	var got []events.Event
	pub := events.NewPublisher()
	pub.Subscribe(events.PersonalRecord, events.HandlerFunc(func(e events.Event) {
		got = append(got, e)
	}))

	return service.New(repos, formula, pub), &got
}

func TestLogWorkout_DetectsPersonalRecord(t *testing.T) {
	svc, prEvents := newTestService(t, onerm.Epley{})

	// First workout is always a PR (no prior history).
	if _, err := svc.LogWorkout(models.Workout{
		Sets: []models.Set{{ExerciseID: 1, Reps: 5, Weight: 100}},
	}); err != nil {
		t.Fatalf("first log: %v", err)
	}
	if len(*prEvents) != 1 {
		t.Fatalf("expected 1 PR event, got %d", len(*prEvents))
	}

	// A heavier session beats the previous estimated 1RM -> another PR.
	if _, err := svc.LogWorkout(models.Workout{
		Sets: []models.Set{{ExerciseID: 1, Reps: 3, Weight: 130}},
	}); err != nil {
		t.Fatalf("second log: %v", err)
	}
	if len(*prEvents) != 2 {
		t.Fatalf("expected 2 PR events, got %d", len(*prEvents))
	}

	// A lighter session should NOT be a PR.
	if _, err := svc.LogWorkout(models.Workout{
		Sets: []models.Set{{ExerciseID: 1, Reps: 5, Weight: 60}},
	}); err != nil {
		t.Fatalf("third log: %v", err)
	}
	if len(*prEvents) != 2 {
		t.Fatalf("expected still 2 PR events, got %d", len(*prEvents))
	}
}

func TestLogWorkout_Validation(t *testing.T) {
	svc, _ := newTestService(t, onerm.Epley{})

	if _, err := svc.LogWorkout(models.Workout{}); err == nil {
		t.Fatal("expected error for empty workout")
	}
	if _, err := svc.LogWorkout(models.Workout{
		Sets: []models.Set{{ExerciseID: 999, Reps: 5, Weight: 100}},
	}); err == nil {
		t.Fatal("expected error for unknown exercise")
	}
}

// Swapping the strategy changes the estimate, proving the abstraction works.
func TestStrategy_ChangesEstimate(t *testing.T) {
	weight, reps := 100.0, 5
	epley := onerm.Epley{}.Estimate(weight, reps)
	brzycki := onerm.Brzycki{}.Estimate(weight, reps)
	if epley == brzycki {
		t.Fatalf("expected different estimates, both were %.2f", epley)
	}
}
