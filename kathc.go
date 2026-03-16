package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
)

func compile(input program) {
    err := check_errors(input)
    if err != nil {
        log.Fatal(err)
    }

    c_runtime := get_runtime_c_code()

    var output []string = []string{c_runtime}
    
    for _,line := range input {
        if line.opcode == PROC {
            if line.value == 0 {
                output = append(output, "int main() {")
            } else {
                temp1 := fmt.Sprintf("void proc_%d() {", line.value)
                temp2 := fmt.Sprintf("void proc_%d();", line.value)
                output = append(output, temp1)
                output = append([]string{temp2}, output...)
            }
        }
        if line.opcode == END {
            output = append(output, "}")
        }
        if line.opcode == EVAL {
            temp := fmt.Sprintf("proc_%d();", line.value)
            output = append(output, temp)
        }

        if line.opcode == LOOP {
            temp := fmt.Sprintf("if (memory[ptr] != %d) { while (1 == 1) {", line.value)
            output = append(output, temp)
        }
        if line.opcode == UNLOOP {
            temp := fmt.Sprintf("if (memory[ptr] == %d) {break;}}}", line.value)
            output = append(output, temp)
        }

        if line.opcode == PNT {
            temp := fmt.Sprintf("pnt(%d);", line.value)
            output = append(output, temp)
        }
        if line.opcode == SHIFT {
            temp := fmt.Sprintf("shift(%d);", line.value)
            output = append(output, temp)
        }
        if line.opcode == COPY {
            temp := fmt.Sprintf("set(%d);", line.value)
            output = append(output, temp)
        }

        if line.opcode == SET {
            temp := fmt.Sprintf("set(%d);", line.value)
            output = append(output, temp)
        }
        if line.opcode == ADD {
            temp := fmt.Sprintf("add(%d);", line.value)
            output = append(output, temp)
        }
        if line.opcode == ADDN{
            temp := fmt.Sprintf("addn(%d);", line.value)
            output = append(output, temp)
        }
        if line.opcode == SUB {
            temp := fmt.Sprintf("sub(%d);", line.value)
            output = append(output, temp)
        }
        if line.opcode == SUBN {
            temp := fmt.Sprintf("subn(%d);", line.value)
            output = append(output, temp)
        }
        
        if line.opcode == IN {
            output = append(output, "in();")
        }
        if line.opcode == OUT {
            output = append(output, "out();")
        }
    }
    
    output_string := strings.Join(output, "\n")
    err = os.WriteFile("a.c", []byte(output_string), 0666)
    if err != nil {
        log.Fatal(err)
    }
}

func check_errors(input program) error {
     // check if proc 0 exists
    if !has_proc_0(input) {
        return errors.New("entrypoint \"proc 0\" cant be found")
    }
    if !validate_code_blocks(input, PROC, END) {
        return errors.New("incomplete PROC/END blocks")
    }
    if !validate_code_blocks(input, LOOP, UNLOOP) {
        return errors.New("incomplete LOOP/UNLOOP blocks")
    }
    err := valiate_pointers(input)
    if err != nil {
        return err
    }

    return nil
}

func has_proc_0(input program) bool {
    for _, line := range input {
        if line.opcode == PROC && line.value == 0 {
            return true
        }

    }
    
    return false
}

func validate_code_blocks(input program, start instruction, end instruction) bool {
    for x, line := range input {
        if line.opcode == start {
            found := false
            for _, line := range input[x:] {
                if line.opcode == end {
                    found = true
                }
            }
            if found == false {return false}
        }
    }
    for x, line := range input {
        if line.opcode == end {
            found := false
            for _, line := range input[:x] {
                if line.opcode == start {
                    found = true
                }
            }
            if found == false {return false}
        }
    }

    return true
}

func valiate_pointers(input program) error {
    for _, line := range input {
        switch line.opcode {
        case PNT, ADD, SUB, COPY:
            if line.value < 0 || line.value > 65535 {
                return errors.New("attempt to access invalid memory position")
            }
        default:
        }
    }
    return nil
}

