package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/user/tasksync/internal/models"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

func (r *TaskRepository) Create(ctx context.Context, t *models.Task) error {
	q := `INSERT INTO tasks (user_id, title, description, status, due_date) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at, updated_at`
	return r.pool.QueryRow(ctx, q, t.UserID, t.Title, t.Description, t.Status, t.DueDate).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
}

func (r *TaskRepository) Update(ctx context.Context, t *models.Task) error {
	q := `UPDATE tasks SET title=$1, description=$2, status=$3, due_date=$4, updated_at=NOW() WHERE id=$5 AND user_id=$6 RETURNING updated_at`
	return r.pool.QueryRow(ctx, q, t.Title, t.Description, t.Status, t.DueDate, t.ID, t.UserID).Scan(&t.UpdatedAt)
}

func (r *TaskRepository) Delete(ctx context.Context, id, userID int64) (bool, error) {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return false, err
	}
	return cmd.RowsAffected() > 0, nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id, userID int64) (*models.Task, error) {
	q := `SELECT id, user_id, title, description, status, due_date, created_at, updated_at FROM tasks WHERE id=$1 AND user_id=$2`
	row := r.pool.QueryRow(ctx, q, id, userID)
	var t models.Task
	err := row.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.DueDate, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *TaskRepository) ListByUser(ctx context.Context, userID int64, limit, offset int32) ([]models.Task, error) {
	q := `SELECT id, user_id, title, description, status, due_date, created_at, updated_at FROM tasks WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, q, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.DueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}
