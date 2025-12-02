# ==============================================================================
# BASIC Runtime: File I/O Functions (Windows x64)
# ==============================================================================

# ------------------------------------------------------------------------------
# _rt_open - Open file
# ------------------------------------------------------------------------------
# Arguments: rcx=filename, rdx=mode_string
.globl _rt_open
_rt_open:
    push rbp
    mov rbp, rsp
    sub rsp, 32             # Shadow space
    
    # fopen(filename, mode)
    # rcx, rdx already set
    call {libc}fopen
    
    add rsp, 32
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_close - Close file
# ------------------------------------------------------------------------------
# Arguments: rcx=file_ptr
.globl _rt_close
_rt_close:
    push rbp
    mov rbp, rsp
    sub rsp, 32             # Shadow space
    
    # fclose(fp)
    # rcx already set
    call {libc}fclose
    
    add rsp, 32
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_print_to_file - Print string to file
# ------------------------------------------------------------------------------
# Arguments: rcx=fp, rdx=ptr, r8=len
.globl _rt_print_to_file
_rt_print_to_file:
    push rbp
    mov rbp, rsp
    sub rsp, 32             # Shadow space
    
    # fprintf(fp, "%.*s", len, ptr)
    # rcx = fp
    # rdx = fmt
    # r8 = len
    # r9 = ptr
    
    mov r9, rdx             # ptr -> r9 (4th arg)
    mov r8, r8              # len -> r8 (3rd arg)
    lea rdx, [rip + _fmt_str] # fmt -> rdx (2nd arg)
    # rcx = fp (1st arg)
    
    xor eax, eax
    call {libc}fprintf
    
    add rsp, 32
    leave
    ret
