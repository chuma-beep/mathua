# Hamming Codes

## Parity and Redundancy

A Hamming code protects m data bits by adding r parity bits. The parity bits are placed at positions that are powers of two and each covers a different pattern of positions.

The receiver recomputes the parity checks. The pattern of failures, called the syndrome, identifies the position of a single flipped bit, which can then be corrected.

Redundancy is the price of correction: the transmitted word is longer than the data it carries.

## Choosing the Number of Parity Bits

The r parity bits must be able to name every one of the m + r positions plus the no-error case, so the condition is 2 to the power r at least m + r + 1.

For small data sizes the smallest valid r can be found by testing r equal to one, two, three and so on. The resulting code length is m + r.

A code with minimum distance three corrects one error, because the received word is always closest to a unique codeword.

## Codewords and Correction

A systematic Hamming code keeps the data bits in their original order and inserts parity bits between them. A non-systematic code mixes them, but the number of codewords is still 2 to the power m.

The minimum distance of the code determines how many errors can be detected and corrected. Distance d corrects the floor of (d - 1)/2 errors.

These counts let you compare codes by rate and by protection without listing every codeword.

## Theorem (the Hamming code corrects one error)

The $[7,4]$ Hamming code with parity-check columns equal to the binary labels $1,\dots,7$ has minimum distance $3$, corrects every single error, and its syndrome equals the position of that error.

## Proof

A nonzero codeword of weight 1 would make a column of $H$ zero, and none is; weight 2 would make two columns equal, and all seven are distinct. Hence $d\ge3$, and the code contains a weight-3 codeword, so $d=3$. A single error in position $j$ changes the syndrome by the $j$-th column, which is the binary representation of $j$; distinct positions give distinct syndromes, so decoding subtracts the syndrome's column and recovers the codeword. With $d=3$, one error is always correctable and two errors are always detectable but not correctable.

## Worked example

Encode the data $1011$ in positions $3,5,6,7$ with parity bits in positions $1,2,4$.

**Step 1.** $p_1=d_3+d_5+d_7=1+0+1=0$.

**Step 2.** $p_2=d_3+d_6+d_7=1+1+1=1$.

**Step 3.** $p_4=d_5+d_6+d_7=0+1+1=0$.

**Step 4.** The codeword is $(p_1,p_2,d_3,p_4,d_5,d_6,d_7)=(0,1,1,0,0,1,1)$, that is $0110011$.

**Step 5.** Flip position 5: the received word is $0110111$. The syndrome is $H$ applied mod 2, giving $(1,0,1)$.

**Answer.** The syndrome $101$ is the binary label of position 5, so the decoder flips position 5 back and recovers $0110011$.

**Check.** Flipping the corrected word at position 5 returns the received word, and the syndrome of the corrected word is $(0,0,0)$, confirming it is a codeword.

### Common mistake

The code cannot correct two errors: two flips produce a syndrome that is the sum of two columns, which is the label of a third position, so "correcting" it adds a third error. Hamming codes are single-error-correcting by design.
