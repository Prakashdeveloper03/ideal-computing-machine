' Example 5: Loops
' Demonstrates FOR and WHILE loops

PRINT "--- FOR Loop ---"
FOR i = 1 TO 5
    PRINT "Iteration:", i
NEXT i

PRINT "--- FOR Loop with STEP ---"
FOR i = 10 TO 0 STEP -2
    PRINT "Countdown:", i
NEXT i

PRINT "--- WHILE Loop ---"
count = 1
WHILE count <= 3
    PRINT "While count:", count
    count = count + 1
WEND

PRINT "--- DO LOOP ---"
x = 1
DO
    PRINT "Do loop:", x
    x = x + 1
LOOP UNTIL x > 3
