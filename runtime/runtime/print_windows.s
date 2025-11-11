# ==============================================================================
# BASIC Runtime: Print Functions (Windows x64)
# ==============================================================================
#
# Output functions for the BASIC PRINT statement. All functions use libc printf
# for actual output, which handles buffering and platform differences.
#
# Format strings are defined in data_defs.s:
#   _fmt_str     = "%.*s"    - precision-limited string (ptr, len)
#   _fmt_int     = "%ld"     - long integer
#   _fmt_float   = "%g"      - floating point (compact representation)
#   _fmt_char    = "%c"      - single character
#   _fmt_newline = "\n"      - newline
#
# Windows x64 ABI:
#   - Callee-saved: rbx, rbp, rdi, rsi, r12-r15, xmm6-xmm15
#   - Caller-saved: rax, rcx, rdx, r8-r11, xmm0-xmm5
#   - Arguments: RCX, RDX, R8, R9, then stack
#   - Shadow space: 32 bytes required before calls
#
# The {libc} placeholder is replaced with "_" on macOS, "" on Linux/Windows.
# ==============================================================================

# ------------------------------------------------------------------------------
# _rt_print_string - Print a string with explicit length
# ------------------------------------------------------------------------------
# Arguments:
#   rcx = pointer to string data (char*)
#   rdx = string length (size_t)
#
# printf call: printf("%.*s", length, pointer)
#   rcx = format string
#   rdx = precision (string length)
#   r8  = string pointer
# ------------------------------------------------------------------------------
.globl _rt_print_string
_rt_print_string:
    push rbp
    mov rbp, rsp
    sub rsp, 32                 # Shadow space for printf
    
    mov r8, rcx                 # ptr -> r8 (3rd arg)
    # rdx already has len (2nd arg)
    lea rcx, [rip + _fmt_str]   # format string -> rcx (1st arg)
    xor eax, eax
    call {libc}printf
    
    add rsp, 32
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_print_char - Print a single ASCII character
# ------------------------------------------------------------------------------
# Arguments:
#   rcx = character code (int, 0-255)
# ------------------------------------------------------------------------------
.globl _rt_print_char
_rt_print_char:
    push rbp
    mov rbp, rsp
    sub rsp, 32                 # Shadow space
    
    mov rdx, rcx                # char -> rdx (2nd arg)
    lea rcx, [rip + _fmt_char]  # format -> rcx (1st arg)
    xor eax, eax
    call {libc}printf
    
    add rsp, 32
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_print_newline - Print a newline character
# ------------------------------------------------------------------------------
.globl _rt_print_newline
_rt_print_newline:
    push rbp
    mov rbp, rsp
    sub rsp, 32                 # Shadow space
    
    lea rcx, [rip + _fmt_newline]
    xor eax, eax
    call {libc}printf
    
    add rsp, 32
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_print_float - Print a numeric value (integer or floating point)
# ------------------------------------------------------------------------------
# Arguments:
#   xmm0 = value to print (double)
# ------------------------------------------------------------------------------
.globl _rt_print_float
_rt_print_float:
    push rbp
    mov rbp, rsp
    sub rsp, 48                 # Shadow space (32) + alignment (16)
    
    # Check if value is a whole number
    cvttsd2si rax, xmm0     # truncate to integer
    cvtsi2sd xmm1, rax      # convert back to double
    ucomisd xmm0, xmm1      # compare original with truncated
    jne .Lprint_as_float    # if different, has fractional part
    
    # Print as integer (cleaner output)
    mov rdx, rax            # integer value -> rdx (2nd arg)
    lea rcx, [rip + _fmt_int]
    xor eax, eax
    call {libc}printf
    jmp .Lprint_float_done
    
.Lprint_as_float:
    # Print as floating point - value still in xmm0
    # printf("%g", val)
    # rcx = fmt
    # xmm0 = val (passed in xmm0 for varargs? No, usually xmm0 for 2nd arg if float)
    # Windows varargs: floats go in XMM regs AND integer regs?
    # "For floating-point arguments, the value is passed in XMM0, XMM1, XMM2, XMM3.
    #  However, for varargs functions, floating-point values must be duplicated in the corresponding integer registers."
    # Wait, really?
    # "For varargs functions, floating point values are passed in XMM registers, and also duplicated in the corresponding integer registers."
    # So if it's the 2nd arg (rdx), we need it in xmm1 AND rdx.
    
    movq rdx, xmm0          # Duplicate xmm0 to rdx (2nd arg slot)
    movaps xmm1, xmm0       # Move to xmm1 (2nd arg slot for float)
    
    lea rcx, [rip + _fmt_float]
    xor eax, eax
    call {libc}printf
    
.Lprint_float_done:
    add rsp, 48
    leave
    ret
