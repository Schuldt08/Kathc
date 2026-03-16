package main

func get_runtime_c_code() string {
    return `#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>


int64_t memory[4096];  
uint16_t ptr;
int length = sizeof(memory) / sizeof(memory[0]);


void pnt(int64_t arg) {
    if (arg < 0 || arg > 65535) {
        printf("RUNTIME PANIC: attempt to point to invalid memory");
        exit(1);
    }

    ptr = (uint16_t)arg;
} 

void shift(int64_t arg) {
    int64_t new_ptr = ptr + arg;
    if (new_ptr < 0 || new_ptr > 65535) {
        printf("RUNTIME PANIC: attempt to shift pointer to invalid position");
        exit(1);
    }
}

void set(int64_t arg) {
    memory[ptr] = arg;
}

void copy(int64_t arg) {
    if (arg < 0 || arg > 65535) {
        printf("RUNTIME PANIC: attempt to point to invalid memory");
        exit(1);
    }

    memory[ptr] = memory[arg];
}

void add(int64_t arg) {
    if (arg < 0 || arg > 65535) {
        printf("RUNTIME PANIC: attempt to point to invalid memory");
        exit(1);
    }

    memory[ptr] = memory[ptr] + memory[arg];
}

void addn(int64_t arg) {
    memory[ptr] = memory[ptr] + arg;
}

void sub(int64_t arg) {
    if (arg < 0 || arg > 65535) {
        printf("RUNTIME PANIC: attempt to point to invalid memory");
        exit(1);
    }

    memory[ptr] = memory[ptr] - memory[arg]; 
}

void subn(int64_t arg) {
    memory[ptr] = memory[ptr] - arg;
}

void out() {
    printf("%li\n", memory[ptr]);
}

void in() {
    int64_t n;
    scanf("%ld", &n);
    memory[ptr] = n;
}`
}
