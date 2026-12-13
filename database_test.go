package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"task-api/internal/handler"
	"task-api/internal/jwt"
	"task-api/internal/middleware"
)

func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	database, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	return database

}

func createTestTask(t *testing.T, database *pgxpool.Pool, userID int, testTitle string) int {
	t.Helper()
	var taskID int
	ctx := context.Background()
	if err := database.QueryRow(
		ctx,
		`INSERT INTO tasks (user_id, title)
		VALUES ($1, $2) RETURNING id`,
		userID,
		testTitle,
	).Scan(&taskID); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		tag, err := database.Exec(
			ctx,
			`DELETE FROM tasks WHERE id = $1`,
			taskID,
		)

		if err != nil {
			t.Error(err)
			return
		}
		if tag.RowsAffected() != 1 {
			t.Errorf(
				"affected is %d: want %d",
				tag.RowsAffected(),
				1,
			)
		}
	})
	return taskID
}

func createTestUser(t *testing.T, database *pgxpool.Pool, email string) int {
	t.Helper()
	var userID int
	ctx := context.Background()
	password := "test_password"
	if err := database.QueryRow(
		ctx,
		`INSERT INTO users (email, password_hash)
		VALUES ($1, $2) RETURNING id`,
		email, password,
	).Scan(&userID); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		tag, err := database.Exec(
			ctx,
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Error(err)
			return
		}
		if tag.RowsAffected() != 1 {
			t.Errorf("affected is %d: want %d", tag.RowsAffected(), 1)
		}
	})
	return userID
}

func TestGetTaskOwnership(t *testing.T) {
	ctx := context.Background()
	database := testDatabase(t)
	email := "test-get-task-ownership@exmample.com"
	userID := createTestUser(t, database, email)

	var taskID int
	if err := database.QueryRow(
		ctx,
		`INSERT INTO tasks (user_id, title)
		VALUES ($1, $2) RETURNING id`,
		userID, "test_title_01",
	).Scan(&taskID); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		tag, err := database.Exec(
			ctx,
			`DELETE FROM tasks WHERE id = $1`,
			taskID,
		)

		if err != nil {
			t.Error(err)
			return
		}
		if tag.RowsAffected() != 1 {
			t.Errorf("affected is %d: want %d", tag.RowsAffected(), 1)
		}
	})

	secret := "test_secret"
	token, err := jwt.Sign(userID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	authed := middleware.Auth(secret, handler.GetTask(database))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	request.SetPathValue("id", strconv.Itoa(taskID))
	authed.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusOK)
	}
}

func TestGetTaskOtherUser(t *testing.T) {
	ctx := context.Background()
	titleTask := "owner-task"
	secret := "test-get-task-other-user-secret"
	ownerEmail := "test-get-task-other-user-01@example.com"
	otherEmail := "test-ge-task-other-user-02@example.com"
	database := testDatabase(t)
	ownerID := createTestUser(t, database, ownerEmail)
	otherID := createTestUser(t, database, otherEmail)

	var taskID int
	if err := database.QueryRow(
		ctx,
		`INSERT INTO tasks (user_id, title)
		VALUES ($1, $2) RETURNING id`,
		ownerID, titleTask,
	).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		tag, err := database.Exec(
			ctx,
			`DELETE FROM tasks WHERE id = $1`,
			taskID,
		)

		if err != nil {
			t.Error(err)
			return
		}
		if tag.RowsAffected() != 1 {
			t.Errorf("affected is %d: want %d", tag.RowsAffected(), 1)
		}
	})

	token, err := jwt.Sign(otherID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	authed := middleware.Auth(secret, handler.GetTask(database))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	request.SetPathValue("id", strconv.Itoa(taskID))
	authed.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusNotFound)
	}

}

func TestDeleteTaskOtherUser(t *testing.T) {
	ctx := context.Background()
	title := "test-title-ownership"
	secret := "test-delete-task-other-user-secret"
	database := testDatabase(t)
	ownerEmail := "test-delete-task-other-user-secret-01@example.com"
	otherEmail := "test-delete-task-other-user-secret-02@example.com"

	ownerID := createTestUser(t, database, ownerEmail)
	otherID := createTestUser(t, database, otherEmail)

	var taskID int
	if err := database.QueryRow(
		ctx,
		`INSERT INTO tasks (user_id, title)
		VALUES ($1, $2) RETURNING id`,
		ownerID,
		title,
	).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		tag, err := database.Exec(
			ctx,
			`DELETE FROM tasks WHERE id = $1`,
			taskID,
		)

		if err != nil {
			t.Error(err)
			return
		}
		if tag.RowsAffected() != 1 {
			t.Errorf("affected is %d: want %d", tag.RowsAffected(), 1)
		}
	})

	token, err := jwt.Sign(otherID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	authed := middleware.Auth(secret, handler.DeleteTask(database))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodDelete, "/", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	request.SetPathValue("id", strconv.Itoa(taskID))
	authed.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusNotFound)
	}

	var count int
	err = database.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM tasks WHERE id = $1`,
		taskID,
	).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("count is %d: want %d", count, 1)
	}
}

func TestUpdateTaskOtherUser(t *testing.T) {
	ctx := context.Background()
	testTitle := "test-title"
	secret := "test-update-task-other-user"
	database := testDatabase(t)
	ownerEmail := "test-update-task-other-user_01@example.com"
	otherEmail := "test-update-task-other-user_02@example.com"
	ownerID := createTestUser(t, database, ownerEmail)
	otherID := createTestUser(t, database, otherEmail)

	var taskID int
	if err := database.QueryRow(
		ctx,
		`INSERT INTO tasks (user_id, title)
		VALUES ($1, $2) RETURNING id`,
		ownerID,
		testTitle,
	).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		tag, err := database.Exec(
			ctx,
			`DELETE FROM tasks WHERE id = $1`,
			taskID,
		)

		if err != nil {
			t.Error(err)
			return
		}
		if tag.RowsAffected() != 1 {
			t.Errorf("affected is %d: want %d",
				tag.RowsAffected(),
				1,
			)
		}
	})

	token, err := jwt.Sign(otherID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	authed := middleware.Auth(secret, handler.UpdateTask(database))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(`{"title":"title_test_02"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	request.SetPathValue("id", strconv.Itoa(taskID))
	authed.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusNotFound)
	}

	var taskTitle string
	if err := database.QueryRow(
		ctx,
		`SELECT title FROM tasks WHERE id = $1`, taskID,
	).Scan(&taskTitle); err != nil {
		t.Fatal(err)
	}
	if taskTitle != testTitle {
		t.Fatalf("title is %s: want %s",
			taskTitle,
			testTitle,
		)
	}

}

func TestUpdateTaskOwner(t *testing.T) {
	ctx := context.Background()
	firstTitle := "test_update_task_owner_01"
	secondTitle := "test_update_task_owner_02"
	secret := "test_update_task_owner_secret"
	database := testDatabase(t)
	ownerEmail := "test-update-task-owner-01@example.com"
	ownerID := createTestUser(t, database, ownerEmail)

	var taskID int
	err := database.QueryRow(
		ctx,
		`INSERT INTO tasks (user_id, title)
		VALUES ($1, $2) RETURNING id`,
		ownerID, firstTitle,
	).Scan(&taskID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		tag, err := database.Exec(
			ctx,
			`DELETE FROM tasks WHERE id = $1`,
			taskID,
		)

		if err != nil {
			t.Error(err)
			return
		}
		if tag.RowsAffected() != 1 {
			t.Errorf("affected is %d: want %d",
				tag.RowsAffected(),
				1,
			)
		}
	})

	token, err := jwt.Sign(ownerID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	body := fmt.Sprintf(`{"title":%q}`, secondTitle)
	authed := middleware.Auth(secret, handler.UpdateTask(database))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)
	request.SetPathValue("id", strconv.Itoa(taskID))
	authed.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusOK)
	}

	var taskTitle string
	if err := database.QueryRow(
		ctx,
		`SELECT title FROM tasks WHERE id = $1`,
		taskID,
	).Scan(&taskTitle); err != nil {
		t.Fatal(err)
	}

	if taskTitle != secondTitle {
		t.Fatalf(
			"title is %s: want %s",
			taskTitle,
			secondTitle,
		)
	}
}

func TestListTaskOwner(t *testing.T) {
	secret := "test-list-task-owner-secret"
	database := testDatabase(t)
	ownerEmail := "test-list-task-owner-email-01@example.com"
	otherEmail := "test-list-task-owner-email-02@example.com"

	ownerID := createTestUser(t, database, ownerEmail)
	otherID := createTestUser(t, database, otherEmail)

	ownerTitle_01 := "test-list-task-owner-01"
	ownerTitle_02 := "test-list-task-owner-02"
	otherTitle_01 := "test-list-task-other-01"

	ownerTaskID_01 := createTestTask(t, database, ownerID, ownerTitle_01)
	ownerTaskID_02 := createTestTask(t, database, ownerID, ownerTitle_02)
	_ = createTestTask(t, database, otherID, otherTitle_01)

	token, err := jwt.Sign(ownerID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	authed := middleware.Auth(secret, handler.ListTasks(database))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	authed.ServeHTTP(recorder, request)

	var tasks []handler.TaskResponse
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusOK)
	}
	if err := json.NewDecoder(recorder.Body).Decode(&tasks); err != nil {
		t.Fatal(err)
	}

	want := []int{ownerTaskID_01, ownerTaskID_02}
	if len(tasks) != len(want) {
		t.Fatalf("len is %d: want %d",
			len(tasks),
			len(want),
		)
	}

	for index, id := range want {
		if tasks[index].ID != id {
			t.Fatalf(
				"task id is %d: want %d",
				tasks[index].ID,
				id,
			)
		}
	}

}

func TestCreateTaskOwner(t *testing.T) {
	ctx := context.Background()
	database := testDatabase(t)
	testTitle := "test-create-task-owner-title"
	secret := "test-create-task-owner-secret"
	ownerEmail := "test-create-task-owner-email@example.com"
	ownerID := createTestUser(t, database, ownerEmail)

	body := fmt.Sprintf(`{"title":%q}`, testTitle)
	token, err := jwt.Sign(ownerID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	authed := middleware.Auth(secret, handler.CreateTask(database))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)

	authed.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status is %d: want %d",
			recorder.Code,
			http.StatusCreated,
		)
	}

	var task handler.TaskResponse
	if err := json.NewDecoder(recorder.Body).Decode(&task); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		tag, err := database.Exec(
			ctx,
			`DELETE FROM tasks WHERE id = $1`,
			task.ID,
		)

		if err != nil {
			t.Error(err)
			return
		}
		if tag.RowsAffected() != 1 {
			t.Errorf(
				"affected is %d: want %d",
				tag.RowsAffected(),
				1,
			)
		}
	})

	if task.Title != testTitle {
		t.Fatalf("title is %s: want %s",
			task.Title,
			testTitle,
		)
	}

	var gotUserID int
	if err = database.QueryRow(
		ctx,
		`SELECT user_id FROM tasks WHERE id = $1`,
		task.ID,
	).Scan(&gotUserID); err != nil {
		t.Fatal(err)
	}

	if gotUserID != ownerID {
		t.Fatalf(
			"user id is %d: want %d",
			gotUserID,
			ownerID,
		)
	}

}
