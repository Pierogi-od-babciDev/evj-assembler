# EVJ Assembler (RISC-V)

**EVJ** is a fast, lightweight, zero-dependency two-pass assembler for the **RISC-V** architecture, written from scratch in Go by **PierogiDev**. It compiles clean assembly syntax directly into raw flat binary files (`.bin`) ready to run on bare-metal hardware or emulators like QEMU.

---

## Features

* **Two-Pass Compilation:** Full support for forward and backward labels (`loop:`, `func:`).
* **Supported RISC-V Instructions:**
  * **Arithmetic & Logic:** `add`, `sub`, `addi`, `and`, `or`, `xor`
  * **Memory & Stack:** `lui`, `la`, `lbu`, `sb`, `lw`, `sw`
  * **Control Flow & Functions:** `j`, `beq`, `bne`, `blt`, `bge`, `call`, `ret`
  * **System:** `nop`, `wfi`, `ecall`, `ebreak`
* **Registers & ABI Aliases:** Supports both raw names (`x0`–`x31`) and standard ABI aliases (`zero`, `ra`, `sp`, `gp`, `tp`, `t0`–`t6`, `a0`–`a7`, `s0`–`s11`).
* **Data Directives & Literals:** `.string`, `.byte`, `.zero`, character literals (`'A'`, `'\n'`), decimal, and hexadecimal (`0x...`) values.

---
## Installation


### Option A: Download Pre-built Binary (Windows)

1. Go to the [Releases](https://github.com/Pierogi-od-babciDev/evj-assembler/releases) page.
2. Download the latest `evj.exe`.

### Option B: Build from Source

1. Make sure you have [Go](https://go.dev/dl/) (1.21+) and [Git](https://git-scm.com) installed.
2. Clone the repository:
```bash
git clone https://github.com/Pierogi-od-babciDev/evj-assembler
```
3. Enter the project directory:
```bash
cd evj-assembler
```
4. Build the executable:
```bash
go build -o evj.exe
```
---

## Usage & CLI Flags

### Command Structure
> **Note:** To run `evj` without specifying its full path, your terminal must be opened inside the directory where `evj.exe` is located (e.g., `cd path\to\folder`), unless you have added that folder to your Windows **System PATH**.

```bash
evj <input_file> -o <output_file>
```

| Part | Description |
| :--- | :--- |
| `evj` | Runs the EVJ Assembler executable (`evj.exe` on Windows). |
| `<input_file>` | Path to your source code file (e.g. `hello.evj`, `boot.txt`, or any plain text file). _Note: Passing a non-text binary file like `.bin` as input is unsupported and will result in syntax errors_ |
| `-o <output_file>` | Specifies the name of the generated machine code file (defaults to `output.bin` if omitted). Typically `.bin` — _note: even if you name the output file `.txt`, EVJ will still write raw binary machine code bytes into it._ | 


### 1. Assemble your code into a flat binary
```bash
evj hello.txt -o hello.bin
```

### 2. Run in QEMU (Bare-Metal RISC-V)
```bash
qemu-system-riscv64 -machine virt -bios none -nographic -kernel hello.bin
```

### Example (hello.txt)
```asm
# Bare-metal Hello World for QEMU virt UART
la sp, stack_top        # Initialize stack pointer
lui t0, 0x10000         # UART base address

la a0, message
call print

halt:
    wfi
    j halt

print:
    lbu t1, 0(a0)
    beq t1, zero, print_done
    sb t1, 0(t0)
    addi a0, a0, 1
    j print
print_done:
    ret

message:
    .string "Hello from EVJ Assembler v1.0.0!\n"

.zero 64
stack_top:
```

---

## Contributing & Help
Want to help improve **EVJ**? You can contribute by:
* **Testing the assembler** with your own RISC-V assembly programs.
* **Reporting bugs, edge cases, or unclear error messages** in the [Issues](https://github.com/Pierogi-od-babciDev/evj-assembler/issues) tab.
* **Suggesting new instructions or directives** for future versions (`v2.0`)

---

## License

MIT License — Copyright (c) 2026 PierogiDev
