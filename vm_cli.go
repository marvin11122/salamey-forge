package main

import (
	"fmt"
	"os"
)

func runVMCLI(args []string) {
	if len(args) == 0 || args[0] == "asm" {
		fmt.Println("SALAMEY VM — stack machine, 64KiB memory, 8 registers, syscalls")
		fmt.Println("PUSH n POP DUP SWAP ADD SUB MUL DIV MOD AND OR XOR SHL SHR NEG NOT")
		fmt.Println("LOAD a STORE a LDBYTE a STBYTE a  JMP/JZ/JNZ/JL/JGE label  CALL label RET")
		fmt.Println("SETR r GETR r  PRINT  READFILE(strAddr) SCAN SHELL(strAddr) HALT")
		fmt.Println("labels: name:   comments: ;  exit = value on stack at HALT")
		if len(args) == 0 {
			fmt.Println("usage: salamey-forge vm run FILE.svm [root]")
		}
		return
	}
	if args[0] != "run" || len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: salamey-forge vm run FILE.svm [root]")
		os.Exit(1)
	}
	b, err := os.ReadFile(args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	root := "."
	if len(args) > 2 {
		root = args[2]
	}
	code, out, steps, err := RunSource(root, string(b))
	fmt.Print(out)
	fmt.Fprintf(os.Stderr, "[vm] exit=%d steps=%d\n", code, steps)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vm error:", err)
		os.Exit(1)
	}
	if code != 0 {
		os.Exit(int(code))
	}
}
