//Exercise 4.11
//Создайте инструмент, который позволит пользователю создавать, читать, обновлять и закрывать темы GitHub из
//командной строки, вызывая предпочитаемый пользователем текстовый редактор,
//когда требуется ввести текст значительного объема.

package main

import (
	"TempConv/chapter4/ex4.11/issue"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
)

func main() {
	if token := os.Getenv("GITHUB_TOKEN"); token == "" {
		log.Fatal("GITHUB_TOKEN is not set. Please create a token and export it.")
	}

	if len(os.Args) < 4 {
		fmt.Println("Usage: ")
		fmt.Println("read OWNER REPO NUMBER")
		fmt.Println("create OWNER REPO TITLE")
		fmt.Println("update OWNER REPO NUMBER TITLE")
		fmt.Println("close OWNER REPO NUMBER")
		return
	}

	command := os.Args[1]
	owner := os.Args[2]
	repo := os.Args[3]

	client := issue.Client{Owner: owner, Repo: repo}

	switch command {
	case "read":
		if len(os.Args) < 5 {
			fmt.Println("Usage: read OWNER REPO NUMBER")
			return
		}
		number, err := strconv.Atoi(os.Args[4])
		if err != nil {
			fmt.Println(err)
			return
		}
		readIssue(&client, number)

	case "create":
		if len(os.Args) < 5 {
			fmt.Println("Usage: create OWNER REPO TITLE")
			return
		}
		title := os.Args[4]
		createIssue(&client, title)

	case "update":
		if len(os.Args) < 6 {
			fmt.Println("Usage: update OWNER REPO NUMBER TITLE")
			return
		}
		number, err := strconv.Atoi(os.Args[4])
		if err != nil {
			fmt.Println(err)
			return
		}
		title := os.Args[5]
		updateIssue(&client, number, title)

	case "close":
		if len(os.Args) < 5 {
			fmt.Println("Usage: close OWNER REPO NUMBER")
			return
		}
		number, err := strconv.Atoi(os.Args[4])
		if err != nil {
			fmt.Println(err)
			return
		}
		closeIssue(&client, number)

	default:
		fmt.Println("Unknown command, use 'read' or 'create' or 'update' or 'close'")

	}
}

func readIssue(client *issue.Client, number int) {
	i, err := client.GetIssue(number)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Issue #%d\nTitle: %s\nState: [%s]\n\n%s\n\n\n%v",
		i.Number, i.Title, i.State, i.Body, i.CreatedAt)
}

func createIssue(client *issue.Client, title string) {
	body := openEditor("")
	i := &issue.Issue{
		Title: title,
		Body:  body,
	}
	if err := client.CreateIssue(i); err != nil {
		fmt.Println("Creating error: ", err)
		return
	}
	fmt.Println("Created issue")
}

func updateIssue(client *issue.Client, number int, title string) {
	oldIssue, err := client.GetIssue(number)
	if err != nil {
		fmt.Println(err)
		return
	}

	body := openEditor(oldIssue.Body)
	i := &issue.Issue{
		Title: title,
		Body:  body}
	if err := client.UpdateIssue(number, i); err != nil {
		fmt.Println("Updating error: ", err)
		return
	}
	fmt.Println("Updated issue")
}

func closeIssue(client *issue.Client, number int) {
	i := &issue.Issue{
		State: "closed",
	}

	if err := client.UpdateIssue(number, i); err != nil {
		fmt.Println("Closing issue error: ", err)
		return
	}
	fmt.Println("Closed issue")
}

func openEditor(initialContent string) string {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		// дефолтные редакторы под ОС
		if _, err := exec.LookPath("nano"); err == nil {
			editor = "nano"
		} else if _, err := exec.LookPath("vim"); err == nil {

		} else if _, err := exec.LookPath("code"); err == nil {
			editor = "code"
		} else {
			log.Fatal("No suitable editor found. Set $EDITOR environment variable")
		}
	}

	// создаём временный файл
	tmpFile, err := os.CreateTemp("", "issue_*.txt")
	if err != nil {
		log.Fatal("Temp file create error:", err)
	}

	defer func() {
		if err := tmpFile.Close(); err != nil {
			log.Fatal("Warning: failed to close temp file:", err)
		}
		if err := os.Remove(tmpFile.Name()); err != nil {
			log.Fatal("Warning: failed to remove temp file:", err)
		}
	}()

	// записываем начальный текст
	if _, err := tmpFile.WriteString(initialContent); err != nil {
		log.Fatal("Write temp file error:", err)
	}

	// запускаем редактор
	cmd := exec.Command(editor, tmpFile.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatal("Editor error:", err)
	}

	// читаем содержимое после редактирования
	content, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		log.Fatal("Read temp file error:", err)
	}

	return string(content)
}
