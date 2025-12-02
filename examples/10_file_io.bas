' Example 10: File I/O
' Demonstrates writing to a file

filename$ = "test_output.txt"

PRINT "Opening file for output: " + filename$
OPEN filename$ FOR OUTPUT AS #1

PRINT #1, "This is line 1"
PRINT #1, "This is line 2"
PRINT #1, 12345

CLOSE #1
PRINT "File written successfully."

' Note: Reading back requires INPUT # which might not be fully implemented in this example set
