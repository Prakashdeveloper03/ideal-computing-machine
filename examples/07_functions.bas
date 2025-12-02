' Example 7: Functions and Subs
' Demonstrates user-defined procedures

DECLARE SUB Greet(name$)
DECLARE FUNCTION Add(a, b)

PRINT "Calling Sub..."
Greet "User"

PRINT "Calling Function..."
result = Add(10, 20)
PRINT "Result of Add(10, 20):", result

SUB Greet(name$)
    PRINT "Hello, " + name$ + "!"
END SUB

FUNCTION Add(a, b)
    Add = a + b
END FUNCTION
