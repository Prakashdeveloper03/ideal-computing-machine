# ==============================================================================
# BASIC Runtime: Math Functions (Windows x64)
# ==============================================================================

# ------------------------------------------------------------------------------
# _rt_rnd - Generate random number (RND function)
# ------------------------------------------------------------------------------
.globl _rt_rnd
_rt_rnd:
    push rbp
    mov rbp, rsp
    # Xorshift64 (same as Linux)
    mov rax, QWORD PTR [rip + _rng_state]
    mov rcx, rax
    shl rcx, 13
    xor rax, rcx
    mov rcx, rax
    shr rcx, 7
    xor rax, rcx
    mov rcx, rax
    shl rcx, 17
    xor rax, rcx
    mov QWORD PTR [rip + _rng_state], rax
    
    shr rax, 12
    mov rcx, 0x3FF0000000000000
    or rax, rcx
    movq xmm0, rax
    mov rcx, 0x3FF0000000000000
    movq xmm1, rcx
    subsd xmm0, xmm1
    
    leave
    ret

# ------------------------------------------------------------------------------
# _rt_timer - Get seconds since midnight (TIMER function)
# ------------------------------------------------------------------------------
.globl _rt_timer
_rt_timer:
    push rbp
    mov rbp, rsp
    sub rsp, 32             # Shadow space
    
    xor rcx, rcx            # NULL -> rcx (1st arg)
    call {libc}time
    
    xor rdx, rdx
    mov rcx, 86400
    div rcx
    cvtsi2sd xmm0, rdx
    
    add rsp, 32
    leave
    ret
