# Triangular numbers

Each row adds one more object than the row above, so the totals grow quickly.

Triangular numbers count objects arranged in rows that grow by one each time.

Triangular numbers sum the first n positive integers.

## The idea

Triangular numbers sum the first \(n\) positive integers: \(T_1 = 1\), \(T_2 = 1+2 = 3\), \(T_3 = 1+2+3 = 6\), \(T_4 = 10\) and so on. Pairing the first and last terms of \(1 + 2 + \cdots + n\) gives the closed formula \(T_n = n(n+1)/2\), so you never have to add the terms one by one.

## The computation

To find \(T_n\) from its index \(n\), compute \(T_n = n(n+1)/2\). Since one of \(n\) or \(n+1\) is always even, divide the even factor by 2 before multiplying to keep the numbers small.

To go backwards and find the index \(n\) of a given triangular number \(T\), double \(T\) so that \(n(n+1) = 2T\). Because \(n^2 < n(n+1) < (n+1)^2\) for every positive integer \(n\), the index is always the floor of the square root of \(2T\): \(n = \lfloor \sqrt{2T} \rfloor\).

For example, if \(T = 91\), then \(2T = 182\). Since \(13^2 = 169 < 182 < 196 = 14^2\), we get \(n = 13\), and checking \(13 \times 14 / 2 = 91\) confirms it.

## Reading the result

The sequence grows quadratically: doubling \(n\) roughly quadruples \(T_n\). Always check a forward result by verifying that \(2T_n = n(n+1)\), and check an inverse index \(n\) by plugging it back into \(n(n+1)/2\) to recover the given triangular number.

The three sections form one chain. The first names the object, the second computes both forwards and backwards and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Worked example

The fifth triangular number is \(1+2+3+4+5 = 15\), and the shortcut is \(5 \times 6 \div 2 = 15\). The tenth is \(10 \times 11 \div 2 = 55\).

### Common mistake

Multiplying the position by itself instead of by the next number, which gives squares rather than triangles.
