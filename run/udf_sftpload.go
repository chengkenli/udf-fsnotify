/*
 *@author  chengkenli
 *@project goudf
 *@package run
 *@file    udf_sftpload
 *@date    2025/9/15 14:03
 */

package run

import (
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"
	"udf-fsnotify/util"
)

func setupSftpClient(username, host string) (*sftp.Client, error) {
	// 读取私钥文件
	key, err := ioutil.ReadFile(util.Read.Udf.Prod.Privatekey)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return nil, err
	}

	// 解析私钥
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return nil, err
	}

	// SSH客户端配置
	config := &ssh.ClientConfig{
		User: username,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         30 * time.Second,
	}

	// 连接到SSH服务器
	conn, err := ssh.Dial("tcp", host+":22", config)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return nil, err
	}

	// 创建SFTP客户端
	client, err := sftp.NewClient(conn)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return nil, err
	}

	return client, nil
}


func uploadFile(client *sftp.Client,username, host, localPath, remotePath string) error {
	maxRetries := 3
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		// 打开本地文件 (每次重试都重新打开)
		localFile, err := os.Open(localPath)
		if err != nil {
			util.Loggrs.Error(err.Error())
			return err
		}

		// 获取相对路径
		relPath, err := filepath.Rel(util.Read.Udf.Localpath.Main+"/prod", localPath)
		if err != nil {
			localFile.Close()
			util.Loggrs.Error(err.Error())
			return err
		}

		// 创建远程路径
		fullRemotePath := filepath.Join(remotePath, relPath)
		remoteDir := filepath.Dir(fullRemotePath)

		err = client.MkdirAll(remoteDir)
		if err != nil {
			localFile.Close()
			if isConnectionError(err) {
				newClient, err := reconnect(client,username,host)
				if err != nil {
					lastErr = err
					continue
				}
				*client = *newClient
				continue
			}
			return err
		}

		// 创建远程文件
		remoteFile, err := client.Create(fullRemotePath)
		if err != nil {
			localFile.Close()
			if isConnectionError(err) {
				util.Loggrs.Warn("Connection error, will retry: " + err.Error())
				newClient, err := reconnect(client,username,host)
				if err != nil {
					lastErr = err
					continue
				}
				*client = *newClient
				continue
			}
			return err
		}

		// 复制文件内容
		_, err = io.Copy(remoteFile, localFile)
		localFile.Close()
		remoteFile.Close()

		if err != nil {
			if isConnectionError(err) {
				util.Loggrs.Warn("Connection error during copy, will retry: " + err.Error())
				newClient, err := reconnect(client,username,host)
				if err != nil {
					lastErr = err
					continue
				}
				*client = *newClient
				continue
			}
			return err
		}

		return nil
	}

	return lastErr
}

func isConnectionError(err error) bool {
	return strings.Contains(err.Error(), "connection lost") ||
		strings.Contains(err.Error(), "broken pipe") ||
		strings.Contains(err.Error(), "connection reset") ||
		strings.Contains(err.Error(), "use of closed network connection")
}

func reconnect(oldClient *sftp.Client,username, host string) (*sftp.Client, error) {
	oldClient.Close()
	return setupSftpClient(username,host)
}