/*
 *@author  chengkenli
 *@project goudf
 *@package run
 *@file    udf_upload
 *@date    2024/11/22 17:25
 */

package run

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"udf-fsnotify/lark"
	"udf-fsnotify/util"
)

func udfLoad(c *gin.Context) {
	var RemotePath string
	path := c.Query("path")
	env := c.Query("env")

	if path == "" {
		c.String(http.StatusBadRequest, "文件上传失败: 上传路径不明确!")
		return
	}
	if env == "" {
		c.String(http.StatusBadRequest, "文件上传失败: 上传环境不明确!")
		return
	}

	var dir string
	switch env {
	case "prod":
		dir = util.Read.Udf.Localpath.Main+"/prod"
	case "dev":
		dir = util.Read.Udf.Localpath.Main+"/dev"
	default:
		dir = util.Read.Udf.Localpath.Main+"/dev"
	}

	if len(path) == 0 {
		RemotePath = dir + "/"
	} else {
		RemotePath = fmt.Sprintf("%s/%s/", dir, path)
	}
	// 从请求中获取文件
	file, err := c.FormFile("file")
	if err != nil {
		c.String(http.StatusBadRequest, fmt.Sprintf("文件上传失败: %s", err.Error()))
		return
	}
	util.Loggrs.Info(fmt.Sprintf("upload> %s, path:%s", c.ClientIP(), RemotePath))
	// 确保目录存在
	if _, err := os.Stat(RemotePath); os.IsNotExist(err) {
		util.Loggrs.Error("上传目录不存在，不允许访问！")
		c.String(http.StatusInternalServerError, fmt.Sprintf("上传目录不存在，不允许访问！: %s", err.Error()))
		return
		//os.Mkdir(RemotePath, os.ModePerm)
	}
	// 将文件保存到服务器上
	serFile := RemotePath + file.Filename
	err = c.SaveUploadedFile(file, serFile)
	if err != nil {
		util.Loggrs.Error(err.Error())
		c.String(http.StatusInternalServerError, fmt.Sprintf("文件保存失败: %s", err.Error()))
		return
	}

	// 返回成功信息
	var host,vip string
	if util.Read.Udf.Prod.Vip != "" {
		vip = util.Read.Udf.Prod.Vip
	}else {
		vip = util.H.Ip
	}
	switch env {
	case "prod":
		host = fmt.Sprintf("http://%s/%s/%s",vip,path, file.Filename)
	case "dev":
		host = fmt.Sprintf("http://%s:%d/dev/%s/%s",util.H.Ip,util.Read.Udf.Port,path, file.Filename)
	default:
		host = fmt.Sprintf("http://%s:%d/dev/%s/%s",util.H.Ip,util.Read.Udf.Port,path, file.Filename)
	}
	c.String(http.StatusOK, fmt.Sprintf(`文件上传成功，UDF: "file" = "%s"`, host))

	if util.Read.Schema.Larkproxy != "" && util.Read.Schema.Larkrobot != "" {
		go lark.Send2Markdown("JavaUDF 文件上传",c.ClientIP()+","+host,"",[]string{util.Read.Schema.Larkrobot})
	}
}
