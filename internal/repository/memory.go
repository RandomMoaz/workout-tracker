package repository

import (
	"sort"
	"sync"
	"time"

	"workout-api/internal/models"
)

// memTable is a small, concurrency-safe, generic in-memory table.
// Generics let all four repositories share one CRUD implementation instead of
// copy-pasting the same map+mutex logic four times.
type memTable[T any] struct {
	mu     sync.RWMutex
	items  map[int64]T
	nextID int64
	setID  func(*T, int64) // knows how to stamp the ID onto a value
}

func newMemTable[T any](setID func(*T, int64)) *memTable[T] {
	return &memTable[T]{items: make(map[int64]T), setID: setID}
}

func (t *memTable[T]) list() []T {
	t.mu.RLock()
	defer t.mu.RUnlock()
	ids := make([]int64, 0, len(t.items))
	for id := range t.items {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]T, 0, len(ids))
	for _, id := range ids {
		out = append(out, t.items[id])
	}
	return out
}

func (t *memTable[T]) get(id int64) (T, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	v, ok := t.items[id]
	if !ok {
		var zero T
		return zero, ErrNotFound
	}
	return v, nil
}

func (t *memTable[T]) create(v T) T {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.nextID++
	t.setID(&v, t.nextID)
	t.items[t.nextID] = v
	return v
}

func (t *memTable[T]) update(id int64, v T) (T, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.items[id]; !ok {
		var zero T
		return zero, ErrNotFound
	}
	t.setID(&v, id)
	t.items[id] = v
	return v, nil
}

func (t *memTable[T]) delete(id int64) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.items[id]; !ok {
		return ErrNotFound
	}
	delete(t.items, id)
	return nil
}

// --- concrete repositories: thin wrappers that satisfy the interfaces ---

type memoryExerciseRepo struct{ t *memTable[models.Exercise] }

func (r *memoryExerciseRepo) List() []models.Exercise            { return r.t.list() }
func (r *memoryExerciseRepo) Get(id int64) (models.Exercise, error) { return r.t.get(id) }
func (r *memoryExerciseRepo) Create(e models.Exercise) models.Exercise { return r.t.create(e) }
func (r *memoryExerciseRepo) Update(id int64, e models.Exercise) (models.Exercise, error) {
	return r.t.update(id, e)
}
func (r *memoryExerciseRepo) Delete(id int64) error { return r.t.delete(id) }

type memoryWorkoutRepo struct{ t *memTable[models.Workout] }

func (r *memoryWorkoutRepo) List() []models.Workout {
	ws := r.t.list()
	sort.Slice(ws, func(i, j int) bool { return ws[i].Date.After(ws[j].Date) }) // newest first
	return ws
}
func (r *memoryWorkoutRepo) Get(id int64) (models.Workout, error) { return r.t.get(id) }
func (r *memoryWorkoutRepo) Create(w models.Workout) models.Workout {
	if w.Date.IsZero() {
		w.Date = time.Now()
	}
	return r.t.create(w)
}
func (r *memoryWorkoutRepo) Delete(id int64) error { return r.t.delete(id) }

type memoryRoutineRepo struct{ t *memTable[models.Routine] }

func (r *memoryRoutineRepo) List() []models.Routine               { return r.t.list() }
func (r *memoryRoutineRepo) Get(id int64) (models.Routine, error) { return r.t.get(id) }
func (r *memoryRoutineRepo) Create(rt models.Routine) models.Routine { return r.t.create(rt) }
func (r *memoryRoutineRepo) Delete(id int64) error { return r.t.delete(id) }

type memoryTimerRepo struct{ t *memTable[models.TimerPreset] }

func (r *memoryTimerRepo) List() []models.TimerPreset               { return r.t.list() }
func (r *memoryTimerRepo) Get(id int64) (models.TimerPreset, error) { return r.t.get(id) }
func (r *memoryTimerRepo) Create(t models.TimerPreset) models.TimerPreset { return r.t.create(t) }
func (r *memoryTimerRepo) Delete(id int64) error { return r.t.delete(id) }

// newMemoryRepositories wires up the in-memory repositories.
func newMemoryRepositories() *Repositories {
	return &Repositories{
		Exercises: &memoryExerciseRepo{t: newMemTable(func(e *models.Exercise, id int64) { e.ID = id })},
		Workouts:  &memoryWorkoutRepo{t: newMemTable(func(w *models.Workout, id int64) { w.ID = id })},
		Routines:  &memoryRoutineRepo{t: newMemTable(func(r *models.Routine, id int64) { r.ID = id })},
		Timers:    &memoryTimerRepo{t: newMemTable(func(t *models.TimerPreset, id int64) { t.ID = id })},
	}
}
