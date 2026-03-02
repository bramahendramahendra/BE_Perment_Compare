package controllers

import (
	// "fmt"
	// "strings"
	"encoding/json"
    "net/http"
    models "api/briperment/models"
    // srv "api/briperment/service"
    st "api/briperment/struct"
	"github.com/labstack/echo"
)

func GetNotifAll(c echo.Context) error {
	var dataResponse	st.DataResponse
	var request			map[string]interface{}
	var input 			map[string]interface{}

	if c.FormValue("REQUEST") != "" {
		request				= map[string]interface{}{}
		request["REQUEST"]	= c.FormValue("REQUEST")
		jsonMap := make(map[string]interface{})
		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
		if err == nil {
			input	= map[string]interface{}{}
			for k, v := range jsonMap {
				input[k] = v
			}
			input["User"] = c.Request().Header.Get("User")
			
			var mandatory_input []string
			mandatory_input = append(mandatory_input,"Limit")
			mandatory_input = append(mandatory_input,"User")
			// set mandatory input
			
			cek_mandatory := 0
			for _, val := range mandatory_input {
				if input[val] == "" {
					cek_mandatory++
				}
			}

			if cek_mandatory == 0 {		
				
				Datas, count, errorCode, err, errs := models.GetNotifAll(input)
				if err != nil {
					dataResponse = st.Response {
						Response : st.ResponseNil{
							ErrorCode		: "ER-001",
							ResponseCode 	: errorCode,
							ResponseDesc	: err.Error()+ " - "+errs.Error(),
						},
					}
				} else {
					dataResponse = st.Response {
						Response : st.DataAll {
							ErrorCode 		: "ES-000",
							ResponseCode 	: "000",
							ResponseDesc	: "Success",
							ResponseCount	: count,
							ResponseData	: Datas,
						},
					}
				}
			} else {
				dataResponse = st.Response {
					Response : st.ResponseNil{
						ErrorCode		: "ER-001",
						ResponseCode 	: "001",
						ResponseDesc	: "Invalid Data",
					},
				}
			}
		} else {
			dataResponse = st.Response {
				Response : st.ResponseNil{
					ErrorCode		: "ER-001",
					ResponseCode 	: "001",
					ResponseDesc	: "Invalid Data",
				},
			}
		}
	} else {
		dataResponse = st.Response {
			Response : st.ResponseNil{
				ErrorCode		: "ER-001",
				ResponseCode 	: "001",
				ResponseDesc	: "Invalid Data",
			},
		}
	}
	response, _ := json.Marshal(dataResponse)

	// create log auditrail
	req, _ := json.Marshal(request)
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "GetNotifAll", string(req), string(response), "")
	// create log auditrail
	
	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func GetNotifById(c echo.Context) error {
	var dataResponse	st.DataResponse
	var request			map[string]interface{}
	var input 			map[string]interface{}

	if c.FormValue("REQUEST") != "" {
		request				= map[string]interface{}{}
		request["REQUEST"]	= c.FormValue("REQUEST")
		jsonMap := make(map[string]interface{})
		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
		if err == nil {
			input	= map[string]interface{}{}
			for k, v := range jsonMap {
				input[k] = v
			}
			input["User"] = c.Request().Header.Get("User")
			
			var mandatory_input []string
			mandatory_input = append(mandatory_input,"IdNotif")
			// set mandatory input
			
			cek_mandatory := 0
			for _, val := range mandatory_input {
				if input[val] == "" {
					cek_mandatory++
				}
			}

			if cek_mandatory == 0 {		
				
				Datas, err := models.GetNotifById(input)
				if err != nil {
					dataResponse = st.Response {
						Response : st.ResponseNil{
							ErrorCode		: "ER-001",
							ResponseCode 	: "001",
							ResponseDesc	: err.Error(),
						},
					}
				} else {
					dataResponse = st.Response {
						Response : st.Data {
							ErrorCode 		: "ES-000",
							ResponseCode 	: "000",
							ResponseDesc	: "Success",
							ResponseData	: Datas,
						},
					}
				}
			} else {
				dataResponse = st.Response {
					Response : st.ResponseNil{
						ErrorCode		: "ER-001",
						ResponseCode 	: "001",
						ResponseDesc	: "Invalid Data",
					},
				}
			}
		} else {
			dataResponse = st.Response {
				Response : st.ResponseNil{
					ErrorCode		: "ER-001",
					ResponseCode 	: "001",
					ResponseDesc	: "Invalid Data",
				},
			}
		}
	} else {
		dataResponse = st.Response {
			Response : st.ResponseNil{
				ErrorCode		: "ER-001",
				ResponseCode 	: "001",
				ResponseDesc	: "Invalid Data",
			},
		}
	}
	response, _ := json.Marshal(dataResponse)

	// create log auditrail
	req, _ := json.Marshal(request)
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "GetNotifById", string(req), string(response), "")
	// create log auditrail

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}