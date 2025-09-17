package run

import (
	"fmt"
	"github.com/fatih/color"
	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
	"net/http"
	"udf-fsnotify/util"
)

func Run() {
	r := gin.New()
	gin.SetMode(gin.ReleaseMode)
	r.Use(func(c *gin.Context) {
		c.Set(util.KeyRequestId, xid.New().String())
		c.Next()
	})

	// 监控文件夹动态
	c := color.New()
	if util.Read.Udf.Prod.Username != "" && util.Read.Udf.Prod.Privatekey != "" && util.Read.Udf.Prod.Host != nil && util.Read.Udf.Prod.Remotepath != ""{
		util.Loggrs.Info(fmt.Sprintf("distribution mode:[%s]",c.Add(color.FgHiGreen).Sprint("On")))
		go udfFsnotify()
	}else {
		util.Loggrs.Info(fmt.Sprintf("distribution mode:[%s]",c.Add(color.FgHiYellow).Sprint("Off")))
	}

	r.StaticFS("/", http.Dir(util.Read.Udf.Localpath.Main))
	r.POST("/upload", udfLoad)

	port := fmt.Sprintf(":%d", util.Read.Udf.Port)
	err := r.Run(port)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return
	}
}
