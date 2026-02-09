package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gui-sc/api-crud/pkg/dependency"
	"github.com/gui-sc/api-crud/pkg/module/task"
)

func createTableTask(ctx context.Context, dependencies *dependency.Dependency) error {
	return task.CreateTable(ctx, dependencies)
}

func insertTask(ctx *gin.Context, dependencies *dependency.Dependency, task *Task) error {
	_, err := dependencies.Service.PgxClient.Exec(ctx,
		`
	INSERT INTO tasks (title, description, status, priority, due_date, tags)
	VALUES ($1, $2, $3, $4, $5, $6)
	`,
		task.Title,
		task.Description,
		int(task.Status),
		int(task.Priority),
		task.DueDate,
		strings.Join(task.Tags, ","),
	)

	return err
}

func updateTask(ctx *gin.Context, dependencies *dependency.Dependency, task *Task, id int) error {
	result, err := dependencies.Service.PgxClient.Exec(ctx,
		`
		UPDATE tasks 
		SET title = $1, 
		description = $2, 
		status = $3, 
		priority = $4, 
		due_date = $5, 
		tags = $6,
		updated_at = $7
		WHERE id = $8
		`,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.DueDate,
		strings.Join(task.Tags, ","),
		time.Now(),
		id,
	)

	if result.RowsAffected() == 0 {
		return dependencies.Helper.HttpError.NotFound("Tarefa não encontrada!")
	}

	return err
}

func getTask(ctx *gin.Context, dependencies *dependency.Dependency, query *QueryParams) ([]Task, error) {
	var tasks []Task
	var countParam int
	var params []interface{} = []interface{}{}

	queryString := `SELECT id, title, description, status, priority, due_date, tags, created_at, updated_at FROM tasks`

	if query.Priority != 0 || query.Status != 0 {
		queryString += ` WHERE`
	}

	if query.Priority != 0 {
		countParam++
		queryString += fmt.Sprintf(` priority = $%d`, countParam)
		params = append(params, query.Priority)
	}

	if query.Status != 0 {
		if countParam > 0 {
			queryString += " AND"
		}
		countParam++
		queryString += fmt.Sprintf(` status = $%d`, countParam)
		params = append(params, query.Status)
	}

	if query.Order != "" && query.Sort == "" {
		return []Task{}, dependencies.Helper.HttpError.BadRequest("O campo order deve ser enviado junto com o campo sort")
	}

	if query.Page != 0 && query.Limit == 0 {
		return []Task{}, dependencies.Helper.HttpError.BadRequest("O campo page deve ser enviado junto com o campo limit")
	}

	if query.Order != "" {
		queryString += fmt.Sprintf(" ORDER BY %s %s", query.Order, query.Sort)
	}

	if query.Page != 0 {
		queryString += fmt.Sprintf(" LIMIT %d OFFSET %d", query.Limit, (query.Page-1)*query.Limit)
	}

	rows, err := dependencies.Service.PgxClient.Query(
		ctx, queryString, params...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task Task
		var tagsStr string
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Priority,
			&task.DueDate,
			&tagsStr,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if tagsStr != "" {
			task.Tags = strings.Split(tagsStr, ",")
		}
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func getTaskById(ctx *gin.Context, dependencies *dependency.Dependency, id int) (Task, error) {
	var task Task
	var tagsStr string

	err := dependencies.Service.PgxClient.QueryRow(
		ctx, `SELECT id, title, description, status, priority, due_date, tags, created_at, updated_at FROM tasks where id = $1`, id,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.Priority,
		&task.DueDate,
		&tagsStr,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		return Task{}, err
	}

	if tagsStr != "" {
		task.Tags = strings.Split(tagsStr, ",")
	}

	return task, nil
}

func deleteTask(ctx *gin.Context, dependencies *dependency.Dependency, id int) error {
	cmd, err := dependencies.Service.PgxClient.Exec(ctx, `
		DELETE FROM tasks where id = $1
	`, id)

	if cmd.RowsAffected() == 0 {
		return dependencies.Helper.HttpError.NotFound("Não foi encontrada nenhuma tarefa com esse ID")
	}

	return err
}
