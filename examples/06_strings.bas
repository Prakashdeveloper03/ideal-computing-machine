' Example 6: String Manipulation
' Demonstrates string functions

s$ = "Hello, BASIC World!"
PRINT "Original:", s$

PRINT "Length:", LEN(s$)
PRINT "Left 5:", LEFT$(s$, 5)
PRINT "Right 6:", RIGHT$(s$, 6)
PRINT "Mid (7, 5):", MID$(s$, 7, 5)

upper$ = "ABC"
lower$ = "abc"
PRINT "Concatenation:", upper$ + " " + lower$

PRINT "ASCII of A:", ASC("A")
PRINT "Char from 65:", CHR$(65)
PRINT "Value of '123':", VAL("123")
PRINT "String of 456:", STR$(456)
