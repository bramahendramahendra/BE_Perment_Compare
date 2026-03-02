package controllers

import (
	"encoding/json"
	"net/http"

	models "api/briperment/models"
	st "api/briperment/struct"

	"github.com/labstack/echo"
)

func InsertMethodUse(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{"nama_method", "desc_method", "tahun", "triwulan"}

		if validateMandatoryFields(input, mandatoryFields) {
			err := models.InsertMethodUse(input)
			dataResponse = createResponse(err, "Success")
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "InsertMethodUse", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func UpdateMethodUse(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{
			"id_method", "nama_method", "desc_method",
			"tahun", "triwulan", "entry_user", "entry_name",
		}

		if validateMandatoryFields(input, mandatoryFields) {
			err := models.UpdateMethodUse(input)
			dataResponse = createResponse(err, "Success")
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "UpdateMethodUse", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func DeleteMethodUse(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {
		// Mandatory input validation
		mandatoryFields := []string{"id_method"}

		if validateMandatoryFields(input, mandatoryFields) {
			err := models.DeleteMethodUse(input)
			dataResponse = createResponse(err, "Success")
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "DeleteMethodUse", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func GetMethodUseAll(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {
		// Mandatory input validation
		mandatoryFields := []string{"User"}

		if validateMandatoryFields(input, mandatoryFields) {
			data, count, errorCode, err, errs := models.GetMethodUseAll(input)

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
	createAuditTrail(c, "GetMethodUseAll", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func GetMethodUseById(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{"id_method"}

		if validateMandatoryFields(input, mandatoryFields) {
			data, _, err, _ := models.GetMethodUseById(input)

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
	createAuditTrail(c, "GetMethodUseById", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}
