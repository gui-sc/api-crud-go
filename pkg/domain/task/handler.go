package task

import (
	"context"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gui-sc/api-crud/pkg/dependency"
)

func createTable(ctx context.Context, dependencies *dependency.Dependency) error {
	return createTableTask(ctx, dependencies)
}

func (r *DefaultHandler) Create(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error) {
	return func(c *gin.Context) (interface{}, error) {
		err := createTable(c, dependencies)

		if err != nil {
			return nil, err
		}

		var body Task

		err = dependencies.Helper.ParseSchema.SchemaValidator(c, map[string]interface{}{
			"body": &body,
		})

		if err != nil {
			return nil, err
		}

		err = body.validate()

		if err != nil {
			return nil, dependencies.Helper.HttpError.BadRequest(err.Error())
		}

		err = insertTask(c, dependencies, &body)

		if err != nil {
			return nil, err
		}

		return dependencies.Helper.HttpResponse.Ok(gin.H{"message": gin.H{
			"Body": body,
		}}), nil
	}
}

func (r *DefaultHandler) Get(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error) {
	return func(c *gin.Context) (interface{}, error) {
		err := createTable(c, dependencies)

		if err != nil {
			return nil, err
		}

		var query QueryParams

		err = dependencies.Helper.ParseSchema.SchemaValidator(c, map[string]interface{}{
			"query": &query,
		})

		if err != nil {
			return nil, err
		}

		tasks, err := getTask(c, dependencies, &query)

		if err != nil {
			return nil, err
		}

		return dependencies.Helper.HttpResponse.Ok(gin.H{"message": gin.H{
			"Tasks":  tasks,
			"Config": query,
		}}), nil
	}
}
func (r *DefaultHandler) GetById(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error) {
	return func(c *gin.Context) (interface{}, error) {
		err := createTable(c, dependencies)

		if err != nil {
			return nil, err
		}

		var uri Params

		err = dependencies.Helper.ParseSchema.SchemaValidator(c, map[string]interface{}{
			"uri": &uri,
		})

		if err != nil {
			return nil, err
		}

		id, err := strconv.Atoi(uri.ID)

		if err != nil {
			return nil, dependencies.Helper.HttpError.BadRequest("ID não é um inteiro")
		}

		task, err := getTaskById(c, dependencies, id)

		if err != nil {
			return nil, err
		}

		return dependencies.Helper.HttpResponse.Ok(gin.H{"message": gin.H{
			"task": task,
		}}), nil
	}
}
func (r *DefaultHandler) Update(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error) {
	return func(c *gin.Context) (interface{}, error) {
		err := createTable(c, dependencies)

		if err != nil {
			return nil, err
		}

		var body Task
		var uri Params

		err = dependencies.Helper.ParseSchema.SchemaValidator(c, map[string]interface{}{
			"body": &body,
			"uri":  &uri,
		})

		if err != nil {
			return nil, err
		}

		id, err := strconv.Atoi(uri.ID)

		if err != nil {
			return nil, dependencies.Helper.HttpError.BadRequest("ID não é um inteiro")
		}

		err = updateTask(c, dependencies, &body, id)

		if err != nil {
			return nil, err
		}

		return dependencies.Helper.HttpResponse.Ok(gin.H{"message": gin.H{}}), nil
	}
}
func (r *DefaultHandler) Delete(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error) {
	return func(c *gin.Context) (interface{}, error) {
		err := createTable(c, dependencies)

		if err != nil {
			return nil, err
		}

		var uri Params

		err = dependencies.Helper.ParseSchema.SchemaValidator(c, map[string]interface{}{
			"uri": &uri,
		})

		if err != nil {
			return nil, err
		}

		id, err := strconv.Atoi(uri.ID)

		if err != nil {
			return nil, dependencies.Helper.HttpError.BadRequest("ID não é um inteiro")
		}

		err = deleteTask(c, dependencies, id)

		return dependencies.Helper.HttpResponse.NoContent(), nil
	}
}
