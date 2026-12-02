# Writing a number in another base

## Place value in any base

A numeral's value is the sum of its digits each multiplied by a power of the base, counted from the right starting at zero. Base ten is the familiar case, and nothing about the rule depends on the base being ten.

So reading a numeral in another base is the same expansion with the powers of ten replaced.

## Expanding the digits

Working from the left and repeatedly multiplying by the base and adding the next digit performs the expansion in one pass, which is why that method is the quick one. The equivalent from the right is to weight each digit by its power of the base and add.

Both give the same value, and the left-to-right pass needs no powers computed separately.

## Bases that are not decimal

Binary and hexadecimal appear wherever a machine's storage is described, because a group of bits is one hexadecimal digit. Base twelve survives in the division of the day and the year into twelfths, which is a reminder that the base is a convention rather than a fact about the numbers.

Converting between bases never changes the value, only the way it is written down.

## Theorem (base expansion is unique)

For an integer $b\ge 2$ and $n\ge 1$, there are unique digits $d_0,\dots,d_k$ with $0\le d_i<b$, $d_k\neq 0$ and $n=\sum_i d_ib^i$.

## Proof

Existence by repeated division: write $n=qb+r$ with $0\le r<b$; then $r=d_0$ and $q$ is represented by the higher digits, so induction on $n$ terminates at $q=0$. Uniqueness: if two expansions agree, subtracting gives $\sum_i (d_i-d_i')b^i=0$. Reducing modulo $b$ kills every term with $i\ge 1$ and leaves $d_0\equiv d_0'$, so those digits agree because both lie in $[0,b)$; divide by $b$ and repeat.

## Worked example

**Step 1.** Express $1000$ in base 7: $1000 = 2\cdot 343 + 314$.

**Step 2.** $314 = 6\cdot 49 + 20$, then $20 = 2\cdot 7+6$.

**Step 3.** Read the digits bottom-up: $2,6,2,6$.

**Answer.** $1000 = 2626_7$.

**Check.** $2\cdot 343 + 6\cdot 49 + 2\cdot 7 + 6 = 686+294+14+6 = 1000$.

### Common mistake

Reading the digits in the order the divisions produced them, which reverses the number ($6262_7 = 2\cdot 2401$ would exceed 1000 and is not even the same digit string).
