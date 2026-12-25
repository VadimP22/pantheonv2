package task_participants

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"backend/internal/benchdb"
	participantsrepo "backend/repository/task_participants"
)

var (
	benchTaskParticipantsCountSink       int64
	benchTaskParticipantsParticipantSink bool
	benchTaskParticipantsErrSink         error
)

type benchTaskParticipantsReadSeed struct {
	activeTaskID         int64
	emptyTaskID          int64
	participantUserID    int64
	nonParticipantUserID int64
	missingTaskID        int64
	missingUserID        int64
}

type benchTaskParticipantsMatrixSeed struct {
	taskIDs       []int64
	userIDs       []int64
	missingTaskID int64
	missingUserID int64
}

func benchNewTaskParticipantsService(b *testing.B) (*TaskParticipantsService, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(participantsrepo.New(db), nil), db
}

func benchSeedTaskParticipantsRead(b *testing.B, db *sql.DB) benchTaskParticipantsReadSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида task_participants: %v", err)
	}
	defer tx.Rollback()

	taskIDs := make([]int64, 0, 300)
	for i := 0; i < 300; i++ {
		res, err := tx.Exec(
			"INSERT INTO tasks (name, icon_item_name) VALUES (?, 'minecraft:stone')",
			fmt.Sprintf("Задача %d", i+1),
		)
		if err != nil {
			b.Fatalf("вставить задачу %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id задачи %d: %v", i, err)
		}
		taskIDs = append(taskIDs, id)
	}

	userIDs := make([]int64, 0, 100)
	for i := 0; i < 100; i++ {
		res, err := tx.Exec(
			"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, 'x', '2026-01-01T00:00:00Z')",
			fmt.Sprintf("bench-user-%d", i+1),
		)
		if err != nil {
			b.Fatalf("вставить пользователя %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id пользователя %d: %v", i, err)
		}
		userIDs = append(userIDs, id)
	}

	for i := 0; i < 100; i++ {
		for j := 0; j < 20; j++ {
			if _, err := tx.Exec(
				"INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)",
				taskIDs[i], userIDs[j],
			); err != nil {
				b.Fatalf("вставить участника task=%d user=%d: %v", taskIDs[i], userIDs[j], err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид task_participants: %v", err)
	}

	return benchTaskParticipantsReadSeed{
		activeTaskID:         taskIDs[0],
		emptyTaskID:          taskIDs[100],
		participantUserID:    userIDs[0],
		nonParticipantUserID: userIDs[20],
		missingTaskID:        999999,
		missingUserID:        999999,
	}
}

func benchSeedTaskParticipantsMatrix(b *testing.B, db *sql.DB, withPairs bool) benchTaskParticipantsMatrixSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида матрицы task_participants: %v", err)
	}
	defer tx.Rollback()

	taskIDs := make([]int64, 0, 300)
	for i := 0; i < 300; i++ {
		res, err := tx.Exec(
			"INSERT INTO tasks (name, icon_item_name) VALUES (?, 'minecraft:stone')",
			fmt.Sprintf("Задача %d", i+1),
		)
		if err != nil {
			b.Fatalf("вставить задачу %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id задачи %d: %v", i, err)
		}
		taskIDs = append(taskIDs, id)
	}

	userIDs := make([]int64, 0, 300)
	for i := 0; i < 300; i++ {
		res, err := tx.Exec(
			"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, 'x', '2026-01-01T00:00:00Z')",
			fmt.Sprintf("bench-user-%d", i+1),
		)
		if err != nil {
			b.Fatalf("вставить пользователя %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id пользователя %d: %v", i, err)
		}
		userIDs = append(userIDs, id)
	}

	if withPairs {
		if _, err := tx.Exec(
			"INSERT INTO task_participants (task_id, user_id) SELECT t.id, u.id FROM tasks t CROSS JOIN users u",
		); err != nil {
			b.Fatalf("засеять пары task_participants: %v", err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид матрицы task_participants: %v", err)
	}

	return benchTaskParticipantsMatrixSeed{
		taskIDs:       taskIDs,
		userIDs:       userIDs,
		missingTaskID: 999999,
		missingUserID: 999999,
	}
}

func BenchmarkTaskParticipantsCount(b *testing.B) {
	b.Run("с участниками", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			n, err := svc.Count(seed.activeTaskID)
			if err != nil {
				b.Fatalf("Count: %v", err)
			}
			if n != 20 {
				b.Fatalf("Count = %d, ожидается 20", n)
			}
			benchTaskParticipantsCountSink = n
		}
	})

	b.Run("задача не найдена", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			n, err := svc.Count(seed.missingTaskID)
			if n != 0 {
				b.Fatalf("Count = %d, ожидается 0", n)
			}
			if !errors.Is(err, ErrNotFound) {
				b.Fatalf("Count: ожидалась ErrNotFound, получено %v", err)
			}
			benchTaskParticipantsCountSink = n
			benchTaskParticipantsErrSink = err
		}
	})
}

func BenchmarkTaskParticipantsIsParticipant(b *testing.B) {
	b.Run("участник", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ok, err := svc.IsParticipant(seed.activeTaskID, seed.participantUserID)
			if err != nil {
				b.Fatalf("IsParticipant: %v", err)
			}
			if !ok {
				b.Fatal("IsParticipant = false, ожидается true")
			}
			benchTaskParticipantsParticipantSink = ok
		}
	})

	b.Run("не участник", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ok, err := svc.IsParticipant(seed.activeTaskID, seed.nonParticipantUserID)
			if err != nil {
				b.Fatalf("IsParticipant: %v", err)
			}
			if ok {
				b.Fatal("IsParticipant = true, ожидается false")
			}
			benchTaskParticipantsParticipantSink = ok
		}
	})

	b.Run("некорректный пользователь", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ok, err := svc.IsParticipant(seed.activeTaskID, 0)
			if ok {
				b.Fatal("IsParticipant = true, ожидается false")
			}
			if !errors.Is(err, ErrInvalidInput) {
				b.Fatalf("IsParticipant: ожидалась ErrInvalidInput, получено %v", err)
			}
			benchTaskParticipantsParticipantSink = ok
			benchTaskParticipantsErrSink = err
		}
	})

	b.Run("задача не найдена", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ok, err := svc.IsParticipant(seed.missingTaskID, seed.participantUserID)
			if ok {
				b.Fatal("IsParticipant = true, ожидается false")
			}
			if !errors.Is(err, ErrNotFound) {
				b.Fatalf("IsParticipant: ожидалась ErrNotFound, получено %v", err)
			}
			benchTaskParticipantsParticipantSink = ok
			benchTaskParticipantsErrSink = err
		}
	})
}

func BenchmarkTaskParticipantsJoin(b *testing.B) {
	b.Run("новая пара", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsMatrix(b, db, false)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			taskID := seed.taskIDs[i%len(seed.taskIDs)]
			userID := seed.userIDs[(i/len(seed.taskIDs))%len(seed.userIDs)]
			err := svc.Join(taskID, userID)
			if err != nil {
				b.Fatalf("Join: %v", err)
			}
			benchTaskParticipantsErrSink = err
		}
	})

	b.Run("некорректный пользователь", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := svc.Join(seed.activeTaskID, 0)
			if !errors.Is(err, ErrInvalidInput) {
				b.Fatalf("Join: ожидалась ErrInvalidInput, получено %v", err)
			}
			benchTaskParticipantsErrSink = err
		}
	})

	b.Run("задача не найдена", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := svc.Join(seed.missingTaskID, seed.participantUserID)
			if !errors.Is(err, ErrNotFound) {
				b.Fatalf("Join: ожидалась ErrNotFound, получено %v", err)
			}
			benchTaskParticipantsErrSink = err
		}
	})

	b.Run("отсутствующий пользователь", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := svc.Join(seed.activeTaskID, seed.missingUserID)
			if !errors.Is(err, ErrInvalidInput) {
				b.Fatalf("Join: ожидалась ErrInvalidInput, получено %v", err)
			}
			benchTaskParticipantsErrSink = err
		}
	})
}

func BenchmarkTaskParticipantsLeave(b *testing.B) {
	b.Run("существующая пара", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsMatrix(b, db, true)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			taskID := seed.taskIDs[i%len(seed.taskIDs)]
			userID := seed.userIDs[(i/len(seed.taskIDs))%len(seed.userIDs)]
			err := svc.Leave(taskID, userID)
			if err != nil {
				b.Fatalf("Leave: %v", err)
			}
			benchTaskParticipantsErrSink = err
		}
	})

	b.Run("некорректный пользователь", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := svc.Leave(seed.activeTaskID, 0)
			if !errors.Is(err, ErrInvalidInput) {
				b.Fatalf("Leave: ожидалась ErrInvalidInput, получено %v", err)
			}
			benchTaskParticipantsErrSink = err
		}
	})

	b.Run("задача не найдена", func(b *testing.B) {
		svc, db := benchNewTaskParticipantsService(b)
		seed := benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := svc.Leave(seed.missingTaskID, seed.participantUserID)
			if !errors.Is(err, ErrNotFound) {
				b.Fatalf("Leave: ожидалась ErrNotFound, получено %v", err)
			}
			benchTaskParticipantsErrSink = err
		}
	})
}
