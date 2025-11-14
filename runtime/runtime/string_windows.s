# ==============================================================================
# BASIC Runtime: String Functions (Windows x64)
# ==============================================================================

# ------------------------------------------------------------------------------
# _rt_val - Convert string to number (VAL function)
# ------------------------------------------------------------------------------
.globl _rt_val
_rt_val:
    push rbp
    mov rbp, rsp
    sub rsp, 32
    
    # strtod(ptr, NULL)
    # rcx = ptr (already there)
    xor rdx, rdx            # endptr = NULL (2nd arg)
    call {libc}strtod       # returns double in xmm0
    
    add rsp, 32
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_str - Convert number to string (STR$ function)
# ------------------------------------------------------------------------------
.globl _rt_str
_rt_str:
    push rbp
    mov rbp, rsp
    sub rsp, 48             # Shadow (32) + Align (16)
    
    # sprintf(buffer, "%g", value)
    lea rcx, [rip + _str_buf]       # buffer -> rcx (1st arg)
    lea rdx, [rip + _fmt_float]     # format -> rdx (2nd arg)
    
    # value in xmm0 -> 3rd arg (r8/xmm2)
    movaps xmm2, xmm0
    movq r8, xmm0
    
    xor eax, eax
    call {libc}sprintf
    
    # Calculate result length
    lea rax, [rip + _str_buf]
    mov rdx, rax
    xor rcx, rcx
.Lstr_len:
    cmp BYTE PTR [rax + rcx], 0
    je .Lstr_done
    inc rcx
    jmp .Lstr_len
.Lstr_done:
    mov rax, rdx
    mov rdx, rcx
    
    add rsp, 48
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_chr - Convert ASCII code to single character (CHR$ function)
# ------------------------------------------------------------------------------
.globl _rt_chr
_rt_chr:
    push rbp
    mov rbp, rsp
    # rcx = code
    lea rax, [rip + _chr_buf]
    mov BYTE PTR [rax], cl          # store char
    mov BYTE PTR [rax + 1], 0
    mov rdx, 1
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_left - Extract leftmost characters (LEFT$ function)
# ------------------------------------------------------------------------------
# Arguments: rcx=ptr, rdx=len, r8=count
.globl _rt_left
_rt_left:
    mov rax, rcx            # result ptr = source ptr
    cmp r8, rdx             # if count > length
    cmova r8, rdx           #   count = length
    mov rdx, r8             # return count in rdx
    ret

# ------------------------------------------------------------------------------
# _rt_right - Extract rightmost characters (RIGHT$ function)
# ------------------------------------------------------------------------------
# Arguments: rcx=ptr, rdx=len, r8=count
.globl _rt_right
_rt_right:
    cmp r8, rdx             # if count > length
    cmova r8, rdx           #   count = length
    mov rax, rcx            # start with source ptr
    add rax, rdx            # point to end
    sub rax, r8             # back up by count
    mov rdx, r8             # return count
    ret

# ------------------------------------------------------------------------------
# _rt_mid - Extract substring (MID$ function)
# ------------------------------------------------------------------------------
# Arguments: rcx=ptr, rdx=len, r8=start, r9=count
.globl _rt_mid
_rt_mid:
    dec r8                  # Convert start to 0-based
    cmp r8, rdx             # If start >= length
    jae .Lmid_empty
    
    mov rax, rcx
    add rax, r8             # result ptr = src + start
    sub rdx, r8             # remaining = length - start
    
    cmp r9, 0               # If count < 0
    jl .Lmid_rest
    
    cmp r9, rdx             # If count > remaining
    cmova r9, rdx           #   count = remaining
    mov rdx, r9             # result length = count
    ret
.Lmid_rest:
    # rdx already has remaining
    ret
.Lmid_empty:
    mov rax, rcx
    xor rdx, rdx
    ret

# ------------------------------------------------------------------------------
# _rt_instr - Find substring position (INSTR function)
# ------------------------------------------------------------------------------
# Arguments: rcx=haystack, rdx=hlen, r8=needle, r9=nlen, [rsp+48]=start
# Note: Caller allocates shadow space (32). Ret addr (8). RBP push (8).
# So 5th arg is at [rbp + 16 + 32] = [rbp + 48]
.globl _rt_instr
_rt_instr:
    push rbp
    mov rbp, rsp
    push rbx
    push r12
    push r13
    push r14
    push r15
    sub rsp, 32             # Shadow space for memcmp
    
    mov r12, rcx            # haystack ptr
    mov r13, rdx            # haystack len
    mov r14, r8             # needle ptr
    mov r15, r9             # needle len
    mov rbx, QWORD PTR [rbp + 48] # start position (5th arg)
    
    dec rbx                 # convert to 0-based
    add r12, rbx            # advance haystack
    sub r13, rbx            # reduce remaining
    
    test r15, r15
    jz .Linstr_at_start
    
.Linstr_loop:
    cmp r13, r15
    jb .Linstr_not_found
    
    # memcmp(haystack, needle, len)
    # rcx, rdx, r8
    mov rcx, r12
    mov rdx, r14
    mov r8, r15
    call {libc}memcmp
    test eax, eax
    jz .Linstr_found
    
    inc r12
    dec r13
    inc rbx
    jmp .Linstr_loop
    
.Linstr_found:
    mov rax, rbx
    add rax, 1
    jmp .Linstr_done
.Linstr_at_start:
    mov rax, rbx
    add rax, 1
    jmp .Linstr_done
.Linstr_not_found:
    xor rax, rax
.Linstr_done:
    add rsp, 32
    pop r15
    pop r14
    pop r13
    pop r12
    pop rbx
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_strcat - Concatenate two strings
# ------------------------------------------------------------------------------
# Arguments: rcx=lptr, rdx=llen, r8=rptr, r9=rlen
.globl _rt_strcat
_rt_strcat:
    push rbp
    mov rbp, rsp
    push r12
    push r13
    push r14
    push r15
    sub rsp, 32             # Shadow space
    
    mov r12, rcx
    mov r13, rdx
    mov r14, r8
    mov r15, r9
    
    # malloc(len + len + 1)
    lea rcx, [r13 + r15 + 1]
    call {libc}malloc
    
    # memcpy(dst, src, len)
    # rcx, rdx, r8
    mov rcx, rax            # dst
    mov rdx, r12            # src
    mov r8, r13             # len
    push rax                # save result
    sub rsp, 8              # align (stack was aligned at entry, -8 pushes, -32 sub... wait)
                            # Entry: aligned. Push RBP (8). Push 4 regs (32). Sub 32. Aligned.
                            # Push RAX (8). Misaligned. Sub 8. Aligned.
    call {libc}memcpy
    
    add rsp, 8
    pop rcx                 # result ptr -> rcx (dst for next memcpy)
    push rcx                # save again
    sub rsp, 8
    
    add rcx, r13            # dst += left_len
    mov rdx, r14            # src = right
    mov r8, r15             # len = right_len
    call {libc}memcpy
    
    add rsp, 8
    pop rax                 # result ptr
    
    lea rcx, [r13 + r15]
    mov BYTE PTR [rax + rcx], 0
    mov rdx, rcx            # total length
    
    add rsp, 32
    pop r15
    pop r14
    pop r13
    pop r12
    leave
    ret
