package task_participants

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"backend/internal/benchdb"
	"backend/lib"
	authmodel "backend/model/auth"
	partrepo "backend/repository/task_participants"
	partsvc "backend/services/task_participants"
)

var benchTaskParticipantsStatusSink int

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

func benchNewTaskParticipantsMux(b *testing.B) (*http.ServeMux, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	repo := partrepo.New(db)
	svc := partsvc.New(repo, nil)
	ctrl := New(svc)
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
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
	b.Run("успех", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/1/participants/count", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("некорректный идентификатор", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/abc/participants/count", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("задача не найдена", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/999999/participants/count", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("внутренняя ошибка", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		if err := db.Close(); err != nil {
			b.Fatalf("закрыть БД: %v", err)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/1/participants/count", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusInternalServerError {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})
}

func BenchmarkTaskParticipantsMe(b *testing.B) {
	b.Run("участник", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/1/participants/me", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("не участник", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 21, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/1/participants/me", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("некорректный идентификатор", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/abc/participants/me", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("без пользователя", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/1/participants/me", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("некорректный пользователь", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 0, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/1/participants/me", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("задача не найдена", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/999999/participants/me", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("внутренняя ошибка", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		if err := db.Close(); err != nil {
			b.Fatalf("закрыть БД: %v", err)
		}
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks/1/participants/me", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusInternalServerError {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})
}

func BenchmarkTaskParticipantsJoin(b *testing.B) {
	b.Run("новая пара", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		seed := benchSeedTaskParticipantsMatrix(b, db, false)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			taskID := seed.taskIDs[i%len(seed.taskIDs)]
			userID := seed.userIDs[(i/len(seed.taskIDs))%len(seed.userIDs)]
			target := "/api/tasks/" + strconv.FormatInt(taskID, 10) + "/participants"
			user := authmodel.User{ID: userID, Nickname: "bench"}
			req := httptest.NewRequest(http.MethodPost, target, nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusNoContent {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("некорректный идентификатор", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/tasks/abc/participants", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("без пользователя", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/tasks/1/participants", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("некорректный пользователь", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 0, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/tasks/1/participants", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("отсутствующий пользователь", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 999999, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/tasks/1/participants", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("задача не найдена", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/tasks/999999/participants", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("внутренняя ошибка", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		if err := db.Close(); err != nil {
			b.Fatalf("закрыть БД: %v", err)
		}
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/tasks/1/participants", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusInternalServerError {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})
}

func BenchmarkTaskParticipantsLeave(b *testing.B) {
	b.Run("существующая пара", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		seed := benchSeedTaskParticipantsMatrix(b, db, true)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			taskID := seed.taskIDs[i%len(seed.taskIDs)]
			userID := seed.userIDs[(i/len(seed.taskIDs))%len(seed.userIDs)]
			target := "/api/tasks/" + strconv.FormatInt(taskID, 10) + "/participants"
			user := authmodel.User{ID: userID, Nickname: "bench"}
			req := httptest.NewRequest(http.MethodDelete, target, nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusNoContent {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("некорректный идентификатор", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodDelete, "/api/tasks/abc/participants", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("без пользователя", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodDelete, "/api/tasks/1/participants", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("некорректный пользователь", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 0, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodDelete, "/api/tasks/1/participants", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("задача не найдена", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		benchSeedTaskParticipantsRead(b, db)
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodDelete, "/api/tasks/999999/participants", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})

	b.Run("внутренняя ошибка", func(b *testing.B) {
		mux, db := benchNewTaskParticipantsMux(b)
		if err := db.Close(); err != nil {
			b.Fatalf("закрыть БД: %v", err)
		}
		user := authmodel.User{ID: 1, Nickname: "bench"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodDelete, "/api/tasks/1/participants", nil)
			req = req.WithContext(lib.WithUser(req.Context(), user))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusInternalServerError {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
			}
			benchTaskParticipantsStatusSink = rec.Code
		}
	})
}
