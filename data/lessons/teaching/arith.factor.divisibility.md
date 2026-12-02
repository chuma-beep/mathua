# Divisibility Rules

Divisibility tests replace long division with a quick check of the digits. They matter because factoring, simplifying fractions and finding common factors all begin with the question of what divides a number. This section builds the tests for two, three, five, nine and ten and explains why each works.

## Rules for Small Divisors

A divisibility rule tests a factor without doing the division. A number is divisible by 2 when its last digit is even, by 5 when it ends in 0 or 5, and by 10 when it ends in 0.

The rule for 3 uses the digit sum. Add the digits and test whether the sum is divisible by 3. The rule for 9 is the same with divisibility by 9. These rules work because ten leaves remainder one when divided by 3 or 9.

## Rules Built From Others

Rules combine when the factors are coprime. A number is divisible by 6 when it is divisible by both 2 and 3. It is divisible by 15 when it is divisible by both 3 and 5.

The combination fails when the factors share a factor. Being divisible by 2 and by 4 does not prove divisibility by 8, because 2 and 4 are not coprime. Test the rule that matches the factor directly.

## Using Rules to Find Factors

Divisibility rules speed up factor searches. Test the small primes in order and stop at the square root of the number. Every factor below the square root pairs with one above it.

The rules also explain why a number such as 1,234,567 is not prime. Its digit sum is 28, which is not divisible by 3, but its last digit is odd, so the test moves on to 7, 11 and the remaining primes.

### Common mistake: testing divisibility by three on the last digit

A number is divisible by three only when the sum of its digits is divisible by three, so fifty-one is divisible because five plus one is six, while thirteen is not. The last digit rule belongs to two, five and ten, and applying it to three gives both false positives and false negatives.

## Worked example

Test 3,912 for divisibility by 3 and by 9. The digit sum is \(3+9+1+2=15\). 15 is divisible by 3, so 3,912 is. 15 is not divisible by 9, so 3,912 is not.
