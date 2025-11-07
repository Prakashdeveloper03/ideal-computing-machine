# ==============================================================================
# BASIC Runtime: Input Functions (Windows x64)
# ==============================================================================

# ------------------------------------------------------------------------------
# _rt_input_string - Read a line of text from stdin
# ------------------------------------------------------------------------------
.globl _rt_input_string
_rt_input_string:
    push rbp
    mov rbp, rsp
    sub rsp, 32                     # Shadow space
    
    # Clear buffer
    lea rcx, [rip + _input_buf]
    mov BYTE PTR [rcx], 0
    
    # scanf("%1023[^\n]", buffer)
    lea rdx, [rip + _input_buf]     # buffer -> rdx (2nd arg)
    lea rcx, [rip + _fmt_input_str] # format -> rcx (1st arg)
    xor eax, eax
    call {libc}scanf
    
    # Consume trailing newline
    call {libc}getchar
    
    # Calculate string length
    lea rax, [rip + _input_buf]
    xor rdx, rdx
.Linput_len:
    cmp BYTE PTR [rax + rdx], 0
    je .Linput_done
    inc rdx
    jmp .Linput_len
.Linput_done:
    add rsp, 32
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_input_number - Read a numeric value from stdin
# ------------------------------------------------------------------------------
.globl _rt_input_number
_rt_input_number:
    push rbp
    mov rbp, rsp
    sub rsp, 48                     # Local var (8) + Shadow (32) + Align (8)
    
    # scanf("%lf", &local_var)
    lea rdx, [rbp - 8]              # addr -> rdx (2nd arg)
    lea rcx, [rip + _fmt_input]     # format -> rcx (1st arg)
    xor eax, eax
    call {libc}scanf
    
    # Consume trailing newline
    call {libc}getchar
    
    # Load result
    movsd xmm0, QWORD PTR [rbp - 8]
    
    add rsp, 48
    leave
    ret
