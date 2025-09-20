package main

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// 静态html文件处理
func staticFile(echoObj *echo.Echo) {

	echoObj.Static("/", "static/pc/home") //根目录设置
	echoObj.Static("/static", "static")   //全路径处理
	echoObj.Static("/upload", "static/pc/upload")
	echoObj.Static("/css", "static/pc/css")
	echoObj.Static("/assets", "static/pc/assets")
	echoObj.Static("/user", "static/pc/user")
}

func main() {
	e := echo.New()
	//日志组件
	e.Use(middleware.Logger())
	//恢复中间件组件
	e.Use(middleware.Recover())
	// e.GET("/", func(c echo.Context) error {
	// 	return c.String(http.StatusOK, "Hello, World!")
	// })
	staticFile(e)

	if err := e.Start(":1323"); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
