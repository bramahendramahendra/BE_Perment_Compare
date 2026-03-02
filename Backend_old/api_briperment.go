package main

import (
	control "api/briperment/controllers"
	"fmt"
	"strings"

	// mdl "api/notifikasi/middlewares"
	model "api/briperment/models"
	st "api/briperment/struct"
	sha256 "crypto/sha256"
	hex "encoding/hex"
	"net/http"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"

	jwt "github.com/dgrijalva/jwt-go"
)

func isAuthorized(endpoint echo.HandlerFunc) echo.HandlerFunc {
	var dataResponse st.DataResponse

	return func(c echo.Context) error {
		if c.Request().Header.Get("signature") != "" && c.Request().Header.Get("appname") != "" {

			code, desc, signature := model.CekLogin(c.RealIP(), c.Request().Header.Get("appname"))

			if code == "000" {
				h := sha256.New()
				h.Write([]byte(signature))
				signingKey := hex.EncodeToString(h.Sum(nil))

				if signingKey == c.Request().Header.Get("signature") {
					endpoint(c)
				} else {
					dataResponse = st.ResponseNil{
						ErrorCode:    "ES-200",
						ResponseCode: "002",
						ResponseDesc: "Signature Invalid",
					}

					return c.JSONPretty(http.StatusOK, dataResponse, "  ")
				}
			} else {
				dataResponse = st.ResponseNil{
					ErrorCode:    code,
					ResponseCode: "001",
					ResponseDesc: desc,
				}

				return c.JSONPretty(http.StatusOK, dataResponse, "  ")
			}
		} else {
			dataResponse = st.ResponseNil{
				ErrorCode:    "ES-201",
				ResponseCode: "002",
				ResponseDesc: "Not Authorized",
			}

			return c.JSONPretty(http.StatusOK, dataResponse, "  ")
		}
		dataResponse = st.ResponseNil{
			ErrorCode:    "ES-201",
			ResponseCode: "002",
			ResponseDesc: "Not Authorized",
		}
		return echo.NewHTTPError(http.StatusInternalServerError, dataResponse, "  ")
	}
}

func checkSession(endpoint echo.HandlerFunc) echo.HandlerFunc {
	var dataResponse st.DataResponse
	return func(c echo.Context) error {
		
		if c.Request().Header.Get("Authorization") != "" && c.Request().Header.Get("User") != "" {
			h := sha256.New()
			h.Write([]byte(c.Request().Header.Get("User")))
			signingKey := hex.EncodeToString(h.Sum(nil))

			stringAuth := c.Request().Header.Get("Authorization")
			splitAuth := strings.Split(stringAuth, " ")
			if stringAuth != "" {
				if splitAuth[0] == "Bearer" && len(splitAuth) > 1 && splitAuth[1] != "null" {
					token, _ := jwt.ParseWithClaims(splitAuth[1], &st.JwtClaims{}, func(token *jwt.Token) (interface{}, error) {
						return []byte(signingKey), nil
					})

					// exp := err.Error()[:16]
					// if exp == "token is expired" {
					// 	models.Logout(c.Request().Header.Get("User"))
					// 	endpoint(c)
					// } else {
					if token.Valid {
						endpoint(c)
					} else {
						dataResponse = st.Response{
							Response: st.ResponseNil{
								ErrorCode:    "ES-200",
								ResponseCode: "002",
								ResponseDesc: "Token Invalid",
							},
						}
						return c.JSONPretty(http.StatusOK, dataResponse, "  ")
					}
					// }
				} else {
					dataResponse = st.Response{
						Response: st.ResponseNil{
							ErrorCode:    "ES-200",
							ResponseCode: "002",
							ResponseDesc: "Token Invalid",
						},
					}

					return c.JSONPretty(http.StatusOK, dataResponse, "  ")
				}
			} else {
				dataResponse = st.Response{
					Response: st.ResponseNil{
						ErrorCode:    "ES-200",
						ResponseCode: "002",
						ResponseDesc: "Token Invalid",
					},
				}

				return c.JSONPretty(http.StatusOK, dataResponse, "  ")
			}
		} else {
			dataResponse = st.Response{
				Response: st.ResponseNil{
					ErrorCode:    "ES-200",
					ResponseCode: "002",
					ResponseDesc: "Token Invalid",
				},
			}

			return c.JSONPretty(http.StatusOK, dataResponse, "  ")
		}
		return echo.NewHTTPError(http.StatusInternalServerError)
	}
}

func main() {
	echo.NotFoundHandler = func(c echo.Context) error {
		var dataResponse st.DataResponse

		dataResponse = st.Response{
			Response: st.ResponseNil{
				ErrorCode:    "ER-900",
				ResponseCode: "099",
				ResponseDesc: "Method Not Found",
			},
		}

		return c.JSONPretty(http.StatusNotFound, dataResponse, "  ")
	}

	e := echo.New()
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		// AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
		// AllowMethods: []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete},
	}))

	e.POST("/LoginBristars", control.LoginBristars)
	e.POST("/Login", control.Login)
	e.POST("/Logout", control.Logout, checkSession)
	e.POST("/GetMenu", control.GetMenu, checkSession)
	e.POST("/GetStatus", control.GetStatus, checkSession)
	e.POST("/GetUserAll", control.GetUserAll, checkSession)
	e.POST("/GetUserById", control.GetUserAll, checkSession)
	e.POST("/GetPerspektifAll", control.GetPerspektifAll, checkSession)
	e.POST("/GetDivisiAll", control.GetDivisiAll, checkSession)
	e.POST("/GetItemKpiAll", control.GetItemKpiAll, checkSession)
	e.POST("/GetMstKeteranganProject", control.GetMstKeteranganProject, checkSession)

	e.POST("/InsertKPI", control.InsertKPI, checkSession)
	e.POST("/GetKPIAll", control.GetKPIAll, checkSession)
	// e.POST("/GetKpiDetailAll", control.GetKpiDetailAll, checkSession)
	// e.POST("/GetKpiEksisting", control.GetKpiEksisting, checkSession)
	e.POST("/ApprovalPenyusunan", control.ApprovalPenyusunan, checkSession)
	e.POST("/PenyusunanBatal", control.PenyusunanBatal, checkSession)
	e.POST("/UpdateKPI", control.UpdateKPI, checkSession)

	// e.POST("/GetRealisasiAll", control.GetRealisasiAll, checkSession)
	e.POST("/UpdateKPITolakan", control.UpdateKPITolakan, checkSession)
	e.POST("/GetRealisasi", control.GetRealisasi, checkSession)
	e.POST("/ApprovalRealisasi", control.ApprovalRealisasi, checkSession)
	e.POST("/InputRealisasi", control.InputRealisasi, checkSession)
	e.POST("/RealisasiBatal", control.RealisasiBatal, checkSession)

	e.POST("/InputValidasi", control.InputValidasi, checkSession)
	e.POST("/ApprovalValidasi", control.ApprovalValidasi, checkSession)
	e.POST("/ValidasiBatal", control.ValidasiBatal, checkSession)
	e.POST("/GetIndikatorPencapaian", control.GetIndikatorPencapaian, checkSession)

	e.POST("/SetPeriodeRealisasi", control.SetPeriodeRealisasi, checkSession)
	e.POST("/GetPeriodeRealisasi", control.GetPeriodeRealisasi, checkSession)
	e.POST("/InsertKpiQualifier", control.InsertKpiQualifier, checkSession)
	e.POST("/UpdateKpiQualifier", control.UpdateKpiQualifier, checkSession)
	e.POST("/DeleteKpiQualifier", control.DeleteKpiQualifier, checkSession)
	e.POST("/GetKpiQualifierAll", control.GetKpiQualifierAll, checkSession)

	e.POST("/InsertMethodUse", control.InsertMethodUse, checkSession)
	e.POST("/UpdateMethodUse", control.UpdateMethodUse, checkSession)
	e.POST("/DeleteMethodUse", control.DeleteMethodUse, checkSession)
	e.POST("/GetMethodUseAll", control.GetMethodUseAll, checkSession)
	e.POST("/GetMethodUseById", control.GetMethodUseById, checkSession)

	e.POST("/InsertChallenge", control.InsertChallenge, checkSession)
	e.POST("/UpdateChallenge", control.UpdateChallenge, checkSession)
	e.POST("/DeleteChallenge", control.DeleteChallenge, checkSession)
	e.POST("/GetChallengeAll", control.GetChallengeAll, checkSession)
	e.POST("/GetChallengeById", control.GetChallengeById, checkSession)

	e.POST("/InsertQualifierDivisi", control.InsertQualifierDivisi, checkSession)
	e.POST("/UpdateQualifierDivisi", control.UpdateQualifierDivisi, checkSession)
	e.POST("/DeleteQualifierDivisi", control.DeleteQualifierDivisi, checkSession)
	e.POST("/GetQualifierDivisiAll", control.GetQualifierDivisiAll, checkSession)
	e.POST("/GetQualifierDivisiById", control.GetQualifierDivisiById, checkSession)

	//NOTIF
	e.POST("/GetNotifAll", control.GetNotifAll, checkSession)
	e.POST("/GetNotifById", control.GetNotifById, checkSession)


	fmt.Println("starting API BRIPERMENT")	
	e.Start(":5678")
}