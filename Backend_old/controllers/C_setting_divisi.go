package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"

	models "api/briperment/models"
	st "api/briperment/struct"

	"github.com/labstack/echo"
)

func validateRequest(c echo.Context) (map[string]interface{}, map[string]interface{}, error) {
	var request map[string]interface{}
	var input map[string]interface{}

	if c.FormValue("REQUEST") == "" {
		return nil, nil, fmt.Errorf("empty request")
	}

	request = map[string]interface{}{
		"REQUEST": c.FormValue("REQUEST"),
	}

	jsonMap := make(map[string]interface{})
	err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
	if err != nil {
		return request, nil, fmt.Errorf("invalid JSON format")
	}

	input = map[string]interface{}{}
	for k, v := range jsonMap {
		input[k] = v
	}
	input["User"] = c.Request().Header.Get("User")

	return request, input, nil
}

func validateMandatoryFields(input map[string]interface{}, fields []string) bool {
	for _, field := range fields {
		if input[field] == "" || input[field] == nil {
			return false
		}
	}
	return true
}

func createResponse(err error, successMsg string) st.DataResponse {
	if err == nil {
		return st.Response{
			Response: st.ResponseNil{
				ErrorCode:    "ES-000",
				ResponseCode: "000",
				ResponseDesc: successMsg,
			},
		}
	}
	return st.Response{
		Response: st.ResponseNil{
			ErrorCode:    "ER-004",
			ResponseCode: "004",
			ResponseDesc: err.Error(),
		},
	}
}

func invalidDataResponse(detail string) st.DataResponse {
	return st.Response{
		Response: st.ResponseNil{
			ErrorCode:    "ER-001",
			ResponseCode: "001",
			ResponseDesc: "Invalid Data" + detail,
		},
	}
}

func createAuditTrail(c echo.Context, operation string, request map[string]interface{}, response []byte) {
	req, _ := json.Marshal(request)
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), operation, string(req), string(response), "")
}

func InsertQualifierDivisi(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{"kostl", "data_qualifier", "entry_user", "entry_name"}

		if validateMandatoryFields(input, mandatoryFields) {
			err := models.InsertQualifierDivisi(input)
			dataResponse = createResponse(err, "Success")
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "InsertQualifierDivisi", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func UpdateQualifierDivisi(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {
		// Mandatory input validation
		mandatoryFields := []string{"id_mst_qualifier_divisi", "kostl", "data_qualifier", "entry_user", "entry_name"}

		if validateMandatoryFields(input, mandatoryFields) {
			err := models.UpdateQualifierDivisi(input)
			dataResponse = createResponse(err, "Success")
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "UpdateQualifierDivisi", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func DeleteQualifierDivisi(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {
		// Mandatory input validation
		mandatoryFields := []string{"id_mst_qualifier_divisi"}

		if validateMandatoryFields(input, mandatoryFields) {
			err := models.DeleteQualifierDivisi(input)
			dataResponse = createResponse(err, "Success")
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "DeleteQualifierDivisi", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func GetQualifierDivisiAll(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{"User"}

		if validateMandatoryFields(input, mandatoryFields) {
			data, count, errorCode, err, errs := models.GetQualifierDivisiAll(input)

			if err != nil {
				dataResponse = st.Response{
					Response: st.ResponseNil{
						ErrorCode:    "ER-004",
						ResponseCode: errorCode,
						ResponseDesc: err.Error() + " - " + errs.Error(),
					},
				}
			} else {
				dataResponse = st.Response{
					Response: st.DataAll{
						ErrorCode:     "ES-000",
						ResponseCode:  "000",
						ResponseDesc:  "Success",
						ResponseCount: count,
						ResponseData:  data,
					},
				}
			}
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "GetQualifierDivisiAll", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func GetQualifierDivisiById(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{"id_mst_qualifier_divisi"}

		if validateMandatoryFields(input, mandatoryFields) {
			data, _, err, _ := models.GetQualifierDivisiById(input)

			if err != nil {
				dataResponse = st.Response{
					Response: st.ResponseNil{
						ErrorCode:    "ER-004",
						ResponseCode: "004",
						ResponseDesc: err.Error(),
					},
				}
			} else {
				dataResponse = st.Response{
					Response: st.Data{
						ErrorCode:    "ES-000",
						ResponseCode: "000",
						ResponseDesc: "Success",
						ResponseData: data,
					},
				}
			}
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "GetQualifierDivisiById", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}
