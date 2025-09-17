/*
 *@author  chengkenli
 *@project goudf
 *@package run
 *@file    udf_fsnotify
 *@date    2025/9/15 14:00
 */

package run

import (
	"fmt"
	"github.com/fsnotify/fsnotify"
	"github.com/pkg/sftp"
	"os"
	"path/filepath"
	"strings"
	"udf-fsnotify/lark"
	"udf-fsnotify/util"
)

func udfFsnotify() {
	// 创建文件监视器
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		util.Loggrs.Error(err.Error())
		return
	}
	defer watcher.Close()

	// 添加要监控的子目录
	strings.Split(util.Read.Udf.Localpath.Subf,",")
	//subDirs := []string{"common", "ec", "fin", "fulfill", "item", "logis", "ods", "ops", "order", "public", "pur", "scm", "stock", "user"}
	subDirs := strings.Split(util.Read.Udf.Localpath.Subf,",")
	for _, dir := range subDirs {
		fullPath := filepath.Join(util.Read.Udf.Localpath.Main+"/prod", dir)
		err = watcher.Add(fullPath)
		if err != nil {
			if strings.Contains(err.Error(),"no such file or directory"){
				os.MkdirAll(fullPath,0775)
			}
			util.Loggrs.Error(err.Error(),",",fullPath)
			continue
		}
	}

	// 处理文件变化事件
	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			if event.Op&fsnotify.Create == fsnotify.Create || event.Op&fsnotify.Write == fsnotify.Write {
				var errs []string
				// 确保是文件而不是目录
				fileInfo, err := os.Stat(event.Name)
				if err != nil || fileInfo.IsDir() {
					continue
				}
				// 判断prod or dev
				remotePath := util.Read.Udf.Prod.Remotepath
				// 上传文件
				for _, remoteHost := range util.Read.Udf.Prod.Host {
					msg := fmt.Sprintf("sftp %s > %s@%s:%s",event.Name,util.Read.Udf.Prod.Username,remoteHost,remotePath)
					err = uploadFile(sftpFile(util.Read.Udf.Prod.Username, remoteHost),util.Read.Udf.Prod.Username, remoteHost, event.Name, remotePath)
					if err != nil {
						util.Loggrs.Error(msg, ",", err.Error())
						errs = append(errs, fmt.Sprintf("%s: %s",remoteHost,err.Error()))
						continue
					}
					util.Loggrs.Info("Ok>",msg)
				}
				msg := fmt.Sprintf("%s %v",event.Name,strings.Join(errs,"\n"))
				if errs != nil {
					go lark.Send2Markdown("JavaUDF 文件分发失败",msg,"",[]string{util.Read.Schema.Larkrobot})
				}else {
					go lark.Send2Markdown("JavaUDF 文件分发成功",msg,"",[]string{util.Read.Schema.Larkrobot})
				}
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			util.Loggrs.Error(err.Error())
		}
	}
}

func sftpFile(username, host string) *sftp.Client {
	// 初始化SFTP客户端
	sftpClient, err := setupSftpClient(username, host)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return sftpClient
	}
	defer sftpClient.Close()
	return sftpClient
}
