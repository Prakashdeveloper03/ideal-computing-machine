' Example 8: Arrays
' Demonstrates array usage

DIM numbers(5)

PRINT "Filling array..."
FOR i = 0 TO 4
    numbers(i) = i * 10
NEXT i

PRINT "Reading array..."
FOR i = 0 TO 4
    PRINT "numbers(" + STR$(i) + ") =", numbers(i)
NEXT i

' 2D Array (if supported, otherwise 1D)
' DIM matrix(2, 2)
' matrix(0, 0) = 1
' PRINT "Matrix(0,0):", matrix(0, 0)
