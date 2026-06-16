package helper

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"

	uuid "github.com/satori/go.uuid"
	"github.com/shirou/gopsutil/process"
	"oj.com/define"
	"oj.com/models"
)

func GetUUID() string {
	return uuid.NewV4().String()
}

func SaveCode(code []byte) (string, error) {
	dirName := "code/" + GetUUID()
	path := dirName + "/main.go"

	// create directory
	if err := os.MkdirAll(dirName, 0777); err != nil {
		return "", err
	}

	// write file
	if err := os.WriteFile(path, code, 0666); err != nil {
		return "", err
	}
	return path, nil

}

func CheckGoCodeValid(path string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	code := string(b)
	for i := 0; i < len(code)-6; i++ {
		if code[i:i+6] == "import" {
			var cur byte
			//skip all space
			for i = i + 7; i < len(code); i++ {
				if code[i] == ' ' || code[i] == '\n' {
					continue
				}
				cur = code[i]
				break
			}
			//check if pakage is valid in ()
			if cur == '(' {
				for i = i + 1; i < len(code); i++ {
					if code[i] == ')' {
						break
					}
					// check for each package
					if code[i] == '"' {
						packageStr := ""
						for i = i + 1; i < len(code); i++ {
							if code[i] == ')' {
								break
							}
							packageStr += string(code[i])
						}
						if _, ok := define.ValidGolangPackageMap[packageStr]; !ok {
							return false, nil
						}
					}
				}

			} else if cur == '"' {
				packageStr := ""
				for i = i + 1; i < len(code); i++ {
					if code[i] == '"' {
						break
					}
					packageStr += string(code[i])
				}
				if _, ok := define.ValidGolangPackageMap[packageStr]; !ok {
					return false, nil
				}
			}
		}
	}
	return true, nil
}

func RunCode(path string, problem models.Problem, testCase *models.TestCase, WA chan string, OOM, CE, AC chan int, EC chan error) {

	// create cmd obj of run code command
	cmd := exec.Command("go", "run", path)
	stdOut := &bytes.Buffer{}
	stdErr := &bytes.Buffer{}
	cmd.Stderr = stdErr
	cmd.Stdout = stdOut
	cmd.Stdin = bytes.NewReader([]byte(testCase.Input))

	//start to run code
	if err := cmd.Start(); err != nil {
		EC <- fmt.Errorf("code fail to start: %s", err)
	}
	pid := cmd.Process.Pid
	p, err := process.NewProcess(int32(pid))

	if err != nil {
		EC <- fmt.Errorf("fail to create process: %s", err)
	}

	// get memory snapshot
	runMem, err := MemSnap(p)
	if err != nil {
		EC <- fmt.Errorf("get memory error: %s", err)
	}

	// check output with test case
	err = cmd.Wait()
	if err != nil {
		if stdErr.String() != "" {
			EC <- fmt.Errorf("code running error: %s", err)
		}
		if err.Error() == "exit status 2" {
			CE <- 1
		}
	}

	// check if less than momory limit
	if runMem > float64(problem.MaxMem) {
		OOM <- 1
	}

	// check result
	if stdOut.String() == testCase.Output+"\n" {
		fmt.Printf("correct!")
		AC <- 1
	} else {
		fmt.Printf("incorrect! %q, %q", stdOut.String(), testCase.Output+"\n")
		WA <- testCase.Output
	}

}

// get realtime memeory costing of thread (Mb)
func MemSnap(p *process.Process) (float64, error) {
	mem, err := p.MemoryInfo()
	if err != nil {
		return -1, err
	}
	return float64(mem.RSS / 1024 / 1024), nil
}
