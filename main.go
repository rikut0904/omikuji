package main

import (
	"net/http"
	"github.com/labstack/echo/v4"
	"omikuji/logic"
)

func main() {
	e := echo.New()
	e.HTTPErrorHandler = customHTTPErrorHandler

	// 静的ファイルの配信
	e.Static("/css", "css")
	e.Static("/js", "js")

	// SPAのため、すべてのページでindex.htmlを返す
	e.GET("/", GetIndex)
	e.GET("/omikuji", GetIndex)
	e.GET("/koi-omikuji", GetIndex)

	e.GET("/api/omikuji", func(c echo.Context) error {
		omikuji := logic.GetOmikuji()
		return c.JSON(http.StatusOK, map[string]string{
			"omikuji": omikuji,
			"description": logic.GetOmikujiDescription(omikuji),
		})
	})
	e.GET("/api/koi-omikuji", func(c echo.Context) error {
		omikuji := logic.GetOmikuji()
		return c.JSON(http.StatusOK, map[string]string{
			"omikuji": omikuji,
			"description": logic.GetKoiOmikujiDescription(omikuji),
		})
	})
	e.Start(":8080")
}

func customHTTPErrorHandler(err error, c echo.Context) {
	code := http.StatusInternalServerError
	message := http.StatusText(code)
	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		message = he.Message.(string)
	}

	if code == http.StatusNotFound {
		c.File("html/404.html")
		return
	}

	c.JSON(code, map[string]interface{}{
		"error": map[string]interface{}{
			"code": code,
			"message": message,
		},
	})
}
	
func GetIndex(c echo.Context) error {
	return c.File("html/index.html")
}