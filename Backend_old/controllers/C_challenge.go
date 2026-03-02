package controllers

import (
	"encoding/json"
	"net/http"

	models "api/briperment/models"
	st "api/briperment/struct"

	"github.com/labstack/echo"
)

func InsertChallenge(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{"nama_challenge", "desc_challenge", "tahun", "triwulan", "entry_user", "entry_name"}

		if validateMandatoryFields(input, mandatoryFields) {
			err := models.InsertChallenge(input)
			dataResponse = createResponse(err, "Success")
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "InsertChallenge", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func UpdateChallenge(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{
			"id_challenge", "nama_challenge", "desc_challenge",
			"tahun", "triwulan", "entry_user", "entry_name",
		}

		if validateMandatoryFields(input, mandatoryFields) {
			err := models.UpdateChallenge(input)
			dataResponse = createResponse(err, "Success")
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "UpdateChallenge", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func DeleteChallenge(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{"id_challenge"}

		if validateMandatoryFields(input, mandatoryFields) {
			err := models.DeleteChallenge(input)
			dataResponse = createResponse(err, "Success")
		} else {
			dataResponse = invalidDataResponse("*")
		}
	}

	response, _ := json.Marshal(dataResponse)
	createAuditTrail(c, "DeleteMethodUse", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func GetChallengeAll(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{"User"}

		if validateMandatoryFields(input, mandatoryFields) {
			data, count, errorCode, err, errs := models.GetChallengeAll(input)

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
	createAuditTrail(c, "GetChallengeAll", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func GetChallengeById(c echo.Context) error {
	var dataResponse st.DataResponse

	request, input, err := validateRequest(c)
	if err != nil {
		dataResponse = invalidDataResponse("***")
	} else {

		mandatoryFields := []string{"id_method"}

		if validateMandatoryFields(input, mandatoryFields) {
			data, _, err, _ := models.GetChallengeById(input)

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
	createAuditTrail(c, "GetChallengeById", request, response)

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}
