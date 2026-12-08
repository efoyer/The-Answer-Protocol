package network

import (
	"bufio"
	"strings"
	"testing"
)

//execute avec 'go test ./network'

func TestConnectCommand(t *testing.T){
	_, err := connectCommand("")
	if err == nil {
		t.Fatalf("connectCommand(''): FAIL -> %s", err)
	}
}

func TestConnectCommandValid(t *testing.T){
	name, err := connectCommand(" Alice ")
	if err != nil {
		t.Fatalf("connectCommand(' Alice '): FAIL -> %s", err)
	}
	if name != "Alice"{
		t.Fatalf("connectCommand(' Alice '): FAIL -> malformed name. Result: %s   Excepted: 'Alice'", name)
	}
}

func TestParseCommand1(t *testing.T){
	command, argsText := parseCommand("connect Alice")
	if command != "CONNECT"{
		t.Fatalf("parseCommand('connect Alice'): FAIL -> malformed command.\n  Result: %s   Excepted: 'CONNECT'", command)
	}
	if argsText != "Alice"{
		t.Fatalf("parseCommand('connect Alice'): FAIL -> malformed args.\n  Result: %s   Excepted: 'Alice'", argsText)
	}
}

func TestParseCommand2(t *testing.T){
	command, argsText := parseCommand("WHO")
	if command != "WHO"{
		t.Fatalf("parseCommand('WHO'): FAIL -> malformed command.\n  Result: %s   Excepted: 'WHO'", command)
	}
	if argsText != ""{
		t.Fatalf("parseCommand('WHO'): FAIL -> malformed args.\n  Result: %s   Excepted: ''", argsText)
	}
}

func TestSplit(t *testing.T){
	str := "WHO\nQUIT\n"
	lecteur := strings.NewReader(str)
	scan := bufio.NewScanner(lecteur)
	scan.Split(splitTAPLines)
	if scan.Scan(){
		if scan.Text() != "WHO"{
			t.Fatalf("Unexpected message: got %q, want 'WHO'", scan.Text())
		}
	} else {
		t.Fatalf("Expected first message %q, but scanning stopped (error: %v)", scan.Text(), scan.Err())
	}

	if scan.Scan(){
		if scan.Text() != "QUIT"{
			t.Fatalf("Unexpected message: got %q, want 'QUIT'", scan.Text())
		}
	} else {
		t.Fatalf("Expected second message %q, but scanning stopped (error: %v)", scan.Text(), scan.Err())
	}

	if scan.Scan(){
		t.Fatalf("Expected end of input, but got an extra message: %q", scan.Text())
	}

	if scan.Err() != nil{
		t.Fatalf("Unexpected scanning error: %v", scan.Err().Error())
	}
}

