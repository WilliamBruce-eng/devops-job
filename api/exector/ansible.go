package exector

import (
	"bufio"
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"strings"
	"time"

	"gopkg.in/yaml.v2"
)

var (
	PlaybookPath = "./ansible/playbooks/"
	FilePath     = PlaybookPath + "files/"
)

type Field struct {
	Type string // 字段对应的组件类型，如input、number等
	Key  string // 字段Key
}

func NewScript(taskId int, taskName string, cfg map[string]interface{}, input []map[string]interface{}, output map[string]struct{ Field string }) error {
	file := md5V(time.Now().UnixNano())
	f, err := os.Create(FilePath + file)
	defer f.Close()
	if err != nil {
		return err
	} else {
		f.Write([]byte(cfg["content"].(string)))
	}

	// 将脚本名称和入参作为content参数
	var args []string
	for _, v := range input {
		args = append(args, fmt.Sprintf("%v", v["value"]))
	}
	content := fmt.Sprintf("%s %s", file, strings.Join(args, " "))

	run("script", taskId, taskName, content)
	// 删除脚本
	// os.Remove(FilePath + file)

	return nil
}

// 并发执行
/* func execute(jobId, modelId int, instances []map[string]interface{}) (succeeded, failed int) {
	wg := sync.WaitGroup{}
	wg.Add(len(instances))
	maxCh := make(chan int, runtime.NumCPU()) // 以CPU核数并发采集
	for _, instance := range instances {
		go func(instance map[string]interface{}) {
			maxCh <- 1

			var cr = resource.CollectorResult{
				JobId:      jobId,
				InstanceId: instance["id"].(int),
				StartedAt:  time.Now(),
			}

			var ms = make(map[string]interface{})
			for k, v := range (sc.C.Models)[modelId] {
				cfg, ok := (sc.C.Collectors)[k]
				if !ok {
					var err error
					if cfg, err = sc.C.LoadConfig(k); err != nil {
						return
					}
				}

				if cfg.Type == "script" {
					f, err := os.Create(cfg.File)
					defer f.Close()
					if err != nil {
						fmt.Println(err.Error())
					} else {
						f.Write([]byte(cfg.Content))
					}
				}

				m, err := collect(cfg, instance[cfg.IpKey].(string), v)
				if err != nil {
					failed++
					cr.Message = err.Error()
					cr.Status = "failed"
				} else {
					succeeded++
					cr.Status = "succeeded"
					for k, v := range m {
						ms[k] = v
					}
				}
			}
			cr.Data, _ = json.Marshal(ms)
			// 采集数据入库
			orm.DB.Create(&cr)

			wg.Done()
			<-maxCh
		}(instance)
	}

	// 等待所有采集任务完成
	wg.Wait()

	return
}
*/

// 通过modelId获取实例列表
/* func fetchInstances(id int) ([]map[string]interface{}, error) {
	var ml []resource.Instance
	if err := orm.DB.Where(&resource.Instance{ModelId: id}).Find(&ml).Error; err != nil {
		return nil, err
	}

	var instances = make([]map[string]interface{}, 0)
	for _, m := range ml {
		var meta map[string]string
		json.Unmarshal(m.Meta, &meta)
		var instance = map[string]interface{}{"id": m.ID}
		// ip字段对应的值
		for k, v := range (sc.C.Mappings)[id] {
			instance[v] = meta[k]
		}
		// 自动采集字段对应的值
		for _, v := range (sc.C.Models)[id] {
			for _, f := range v {
				instance[f.Key] = meta[f.Key]
			}
		}
		instances = append(instances, instance)
	}

	return instances, nil
}
*/

func run(typ string, taskId int, taskName, content string) (rs map[string]interface{}, err error) {
	var (
		cmd    *exec.Cmd
		outb   bytes.Buffer
		stdout string
	)

	vars := map[string]interface{}{
		"ansible_user": "root",
		"hosts":        "10.199.155.185",
		"name":         taskName,
		"content":      content,
	}
	data, err := yaml.Marshal(vars)
	file := "vars/" + md5V(time.Now().UnixNano())
	ioutil.WriteFile(PlaybookPath+file, data, 0644)
	playbook := "ansible/playbooks/"
	switch typ {
	case "playbook":
		playbook += "example1.py"
	case "command":
		playbook += "raw.yml"
	case "script":
		playbook += "script.yml"
	}

	cmd = exec.Command("ansible-playbook", playbook, "-e", fmt.Sprintf("var=%s task_id=%d", file, taskId))
	cmd.Stdout = &outb
	err = cmd.Run()
	out := outb.String()
	// fmt.Println("out", out, err)
	scanner := bufio.NewScanner(strings.NewReader(out))
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		text := scanner.Text()
		if strings.Contains(text, "[result] => ") {
			stdout = strings.SplitN(text, " => ", 2)[1]
			fmt.Println(stdout)
		}
	}
	if err != nil {
		var e struct {
			Msg    string `json:"msg"`
			Stdout string `json:"stdout"`
		}
		/* ss := strings.Split(stdout, "=> ")
		// fmt.Println("err", ss)
		if len(ss) != 2 {
			return nil, errors.New("输出格式错误：" + out)
		} */
		if err := json.Unmarshal([]byte(stdout), &e); err != nil {
			return nil, err
		}
		fmt.Println("e.Msg", e.Msg, e.Stdout)
		return nil, errors.New(e.Msg)
	}
	// 删除vars文件
	// os.Remove(PlaybookPath + file)

	return
}

func md5V(n int64) string {
	var buf = make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(n))
	h := md5.New()
	h.Write([]byte(buf))
	return hex.EncodeToString(h.Sum(nil))
}
