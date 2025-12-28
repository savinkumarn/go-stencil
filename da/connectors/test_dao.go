package connectors

import (
	"context"

	"github.com/savinkumarn/go-stencil/da/constants"
	"github.com/savinkumarn/go-stencil/dom/models"
	"github.com/savinkumarn/go-stencil/utils"
)

// TestDAO handles database operations for Test table
type TestDAO struct {
	connector DBConnector
	logger    *utils.Logger
}

// NewTestDAO creates a new TestDAO instance
func NewTestDAO(connector DBConnector) *TestDAO {
	return &TestDAO{
		connector: connector,
		logger:    utils.NewLogger("test_dao.go"),
	}
}

// Create inserts a new test record into the database
func (dao *TestDAO) Create(ctx context.Context, test *models.Test) *utils.Exception {
	var exception *utils.Exception

	query := `INSERT INTO public."Test" (id, name) VALUES ($1, $2)`

	markers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_START)
	info := map[string]interface{}{"test_id": test.ID, "operation": "create"}
	dao.logger.InfoWithData(ctx, "Creating test record", markers, info)

	_, err := dao.connector.ExecuteNonQuery(ctx, query, test.ID, test.Name)
	if err != nil {
		failMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_FAILED)
		dao.logger.ErrorWithMarkers(ctx, "Failed to create test record", failMarkers, err)
		exception = err
	} else {
		successMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_SUCCESS)
		dao.logger.InfoWithData(ctx, "Test record created successfully", successMarkers, info)
	}

	return exception
}

// GetByID retrieves a test record by ID
func (dao *TestDAO) GetByID(ctx context.Context, id string) (*models.Test, *utils.Exception) {
	var test *models.Test
	var exception *utils.Exception

	query := `SELECT id, name FROM public."Test" WHERE id = $1`

	markers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_START)
	info := map[string]interface{}{"test_id": id, "operation": "getByID"}
	dao.logger.InfoWithData(ctx, "Fetching test record by ID", markers, info)

	rows, err := dao.connector.ExecuteQuery(ctx, query, id)
	if err != nil {
		failMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_FAILED)
		dao.logger.ErrorWithMarkers(ctx, "Failed to fetch test record", failMarkers, err)
		exception = err
	} else {
		defer rows.Close()

		if rows.Next() {
			test = &models.Test{}
			if scanErr := rows.Scan(&test.ID, &test.Name); scanErr != nil {
				failMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_FAILED)
				dao.logger.ErrorWithMarkers(ctx, "Failed to scan test record", failMarkers, utils.Wrap(scanErr, "DB_SCAN_FAILED"))
				exception = utils.Wrap(scanErr, "DB_SCAN_FAILED")
				test = nil
			} else {
				successMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_SUCCESS)
				dao.logger.InfoWithData(ctx, "Test record fetched successfully", successMarkers, info)
			}
		} else {
			successMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_SUCCESS)
			dao.logger.InfoWithData(ctx, "Test record not found", successMarkers, info)
			exception = utils.NewException("NOT_FOUND", "Test record not found")
		}
	}

	return test, exception
}

// Update updates an existing test record
func (dao *TestDAO) Update(ctx context.Context, id string, name string) *utils.Exception {
	var exception *utils.Exception

	query := `UPDATE public."Test" SET name = $1 WHERE id = $2`

	markers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_START)
	info := map[string]interface{}{"test_id": id, "operation": "update"}
	dao.logger.InfoWithData(ctx, "Updating test record", markers, info)

	result, err := dao.connector.ExecuteNonQuery(ctx, query, name, id)
	if err != nil {
		failMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_FAILED)
		dao.logger.ErrorWithMarkers(ctx, "Failed to update test record", failMarkers, err)
		exception = err
	} else {
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			successMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_SUCCESS)
			dao.logger.InfoWithData(ctx, "Test record not found for update", successMarkers, info)
			exception = utils.NewException("NOT_FOUND", "Test record not found")
		} else {
			successMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_SUCCESS)
			dao.logger.InfoWithData(ctx, "Test record updated successfully", successMarkers, info)
		}
	}

	return exception
}

// Delete removes a test record from the database
func (dao *TestDAO) Delete(ctx context.Context, id string) *utils.Exception {
	var exception *utils.Exception

	query := `DELETE FROM public."Test" WHERE id = $1`

	markers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_START)
	info := map[string]interface{}{"test_id": id, "operation": "delete"}
	dao.logger.InfoWithData(ctx, "Deleting test record", markers, info)

	result, err := dao.connector.ExecuteNonQuery(ctx, query, id)
	if err != nil {
		failMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_FAILED)
		dao.logger.ErrorWithMarkers(ctx, "Failed to delete test record", failMarkers, err)
		exception = err
	} else {
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			successMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_SUCCESS)
			dao.logger.InfoWithData(ctx, "Test record not found for deletion", successMarkers, info)
			exception = utils.NewException("NOT_FOUND", "Test record not found")
		} else {
			successMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_SUCCESS)
			dao.logger.InfoWithData(ctx, "Test record deleted successfully", successMarkers, info)
		}
	}

	return exception
}

// GetAll retrieves all test records
func (dao *TestDAO) GetAll(ctx context.Context) ([]*models.Test, *utils.Exception) {
	var tests []*models.Test
	var exception *utils.Exception

	query := `SELECT id, name FROM public."Test" ORDER BY id`

	markers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_START)
	info := map[string]interface{}{"operation": "getAll"}
	dao.logger.InfoWithData(ctx, "Fetching all test records", markers, info)

	rows, err := dao.connector.ExecuteQuery(ctx, query)
	if err != nil {
		failMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_FAILED)
		dao.logger.ErrorWithMarkers(ctx, "Failed to fetch test records", failMarkers, err)
		exception = err
	} else {
		defer rows.Close()

		tests = make([]*models.Test, 0)
		for rows.Next() {
			test := &models.Test{}
			if scanErr := rows.Scan(&test.ID, &test.Name); scanErr != nil {
				failMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_FAILED)
				dao.logger.ErrorWithMarkers(ctx, "Failed to scan test record", failMarkers, utils.Wrap(scanErr, "DB_SCAN_FAILED"))
				exception = utils.Wrap(scanErr, "DB_SCAN_FAILED")
				tests = nil
				break
			}
			tests = append(tests, test)
		}

		if exception == nil {
			successMarkers := utils.NewMarkers().Bookmark(constants.DAO_OPERATION_SUCCESS)
			resultInfo := map[string]interface{}{"operation": "getAll", "count": len(tests)}
			dao.logger.InfoWithData(ctx, "Test records fetched successfully", successMarkers, resultInfo)
		}
	}

	return tests, exception
}
