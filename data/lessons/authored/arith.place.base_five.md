# Base-five place value

Base-five writes a number with the digits 0-4, using powers of five as place values. It follows the same place-value idea as base-ten, only each step to the left multiplies by five instead of ten.

## Place values in base five

Just as base-ten places are 1, 10, 100, the base-five places grow by fives:

| Place | Value | Power of five |
|-------|-------|---------------|
| ones  | 1     | \(5^0\)       |
| fives  | 5     | \(5^1\)       |
| twenty-fives | 25  | \(5^2\)       |
| one-twenty-fives | 125 | \(5^3\)   |

Each position to the left is worth five times the position to its right. The rightmost digit is always ones.

**Example:** What does 321₅ mean in base-ten?
Read each digit by its place:

| Digit | Place       | Value  | Contribution |
|-------|-------------|--------|--------------|
| 3     | twenty-fives | 25   | 3 × 25 = 75 |
| 2     | fives       | 5    | 2 × 5 = 10  |
| 1     | ones         | 1    | 1 × 1 = 1   |

Add the contributions: 75 + 10 + 1 = 86. So 321₅ = 86.

## Converting from base ten to base five

To write a base-ten number in base five, repeatedly divide by five and record the remainders. Read the remainders from bottom to top.

**Example:** Write 47 in base five.

| Step | Divide by 5 | Quotient | Remainder |
|------|-------------|----------|-----------|
| 1    | 47 ÷ 5      | 9        | 2         |
| 2    | 9 ÷ 5       | 1        | 4         |
| 3    | 1 ÷ 5       | 0        | 1         |

Read the remainders from bottom to top: 1, 4, 2. So 47 = 142₅.

Check: 1 × 25 + 4 × 5 + 2 × 1 = 25 + 20 + 2 = 47.

## Digits in base five

The allowed digits are 0, 1, 2, 3, 4. A base-five numeral never contains 5 or higher — that is where a carry happens. When you count in base five: 0, 1, 2, 3, 4, 10₅, 11₅, 12₅, 13₅, 14₅, 20₅. Notice that 5 in base ten is written as 10₅: one five and zero ones.

![Base-five blocks showing groups of five cubes arranged as rods](/diagrams/arithmetic/base-five-blocks.svg)

The blocks work the same way as base-ten blocks, but each rod holds five cubes and each square holds five rods (25 cubes). Five ones regroup into one five, and five fives regroup into one twenty-five.

## Relating to base ten

A base-ten number is a sum of digits times powers of ten. A base-five number is a sum of digits times powers of five. The two are interchangeable:

| Base-ten | Base-five | Check                        |
|----------|-----------|------------------------------|
| 0        | 0₅       | 0                            |
| 4        | 4₅       | 4 × 1 = 4                    |
| 5        | 10₅      | 1 × 5 + 0 × 1 = 5           |
| 12       | 22₅      | 2 × 5 + 2 × 1 = 12          |
| 30       | 110₅     | 1 × 25 + 1 × 5 + 0 = 30    |
| 64       | 224₅     | 2 × 25 + 2 × 5 + 4 = 64    |

---

Practice should be answered without a calculator first. Write the place-value expansion, substitute the published values and state the integer result. Then check by converting in the other direction before moving to the next question.
