package game

import "sync"

// MoveQueue is a thread-safe FIFO queue of moves for a player.
type MoveQueue struct {
	mu    sync.Mutex
	moves []Move
}

// Push adds a move to the end of the queue.
func (q *MoveQueue) Push(m Move) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.moves = append(q.moves, m)
}

// Pop removes and returns the first move, or returns false if empty.
func (q *MoveQueue) Pop() (Move, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.moves) == 0 {
		return Move{}, false
	}
	m := q.moves[0]
	q.moves = q.moves[1:]
	return m, true
}

// UndoLast removes the last queued move, or returns false if empty.
func (q *MoveQueue) UndoLast() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.moves) == 0 {
		return false
	}
	q.moves = q.moves[:len(q.moves)-1]
	return true
}

// Clear removes all queued moves.
func (q *MoveQueue) Clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.moves = q.moves[:0]
}

// Len returns the number of queued moves.
func (q *MoveQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.moves)
}
