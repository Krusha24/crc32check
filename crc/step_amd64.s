#include "textflag.h"

// func crcStepAsm(crc uint32) uint32
TEXT ·crcStepAsm(SB), NOSPLIT, $0-12
    MOVL crc+0(FP), AX
    MOVL AX, BX
    ANDL $1, BX
    SHRL $1, AX
    CMPL BX, $0
    JEQ done
    XORL $0xEDB88320, AX
    
    done:
    MOVL AX, ret+8(FP)
    RET
    