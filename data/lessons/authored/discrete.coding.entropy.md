# Shannon entropy

Shannon entropy measures the average surprise of a source. It is the expected negative logarithm of the symbol probability and bounds the best possible prefix-code length.

## The definition

For probabilities \(p_i\), entropy is \(H=-\sum p_i\log_2 p_i\) bits. A fair coin has one bit and a certain symbol has none.

## Units

Base-two logarithms measure bits, natural logarithms measure nats, and the two differ by the constant \(\ln 2\).

## The coding bound

Any prefix code has average length at least \(H\), and Huffman coding comes within one bit of it.

To check your understanding, weight by probability, choose the logarithm base and compare average length.

Entropy is a property of the source, not of a particular code. It sets the floor that every lossless code must respect.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Shannon's source coding bound)

For a source with probabilities $p_1,\dots,p_n$, the entropy $H=-\sum_i p_i\log_2 p_i$ satisfies $H\le \bar L<H+1$, where $\bar L$ is the expected length of any optimal binary prefix code for the source.

## Proof

For the lower bound, Kraft's inequality $\sum_i 2^{-\ell_i}\le1$ for prefix code lengths, together with $\log_2 x\le x-1$ applied to $2^{-\ell_i}/p_i$, gives $\sum_i p_i(\log_2 p_i+\ell_i)\le\sum_i(2^{-\ell_i}-p_i)\le0$, which rearranges to $H\le\bar L$. For the upper bound, the Huffman construction produces lengths $\ell_i\le\lceil-\log_2 p_i\rceil\le-\log_2 p_i+1$, and weighting by $p_i$ and summing gives $\bar L\le H+1$.

## Worked example

Take the dyadic source with probabilities $\tfrac12,\tfrac14,\tfrac18,\tfrac1{16},\tfrac1{32},\tfrac1{32}$.

**Step 1.** Entropy: $\tfrac12(1)+\tfrac14(2)+\tfrac18(3)+\tfrac1{16}(4)+\tfrac1{32}(5)+\tfrac1{32}(5)=0.5+0.5+0.375+0.25+0.15625+0.15625$.

**Step 2.** Sum: $1.9375$ bits.

**Step 3.** Huffman merges the two smallest repeatedly, producing code lengths $1,2,3,4,5,5$ for these probabilities, so $\bar L=1.9375$ as well.

**Answer.** $H=\bar L=1.9375$ bits, and the upper bound $H+1=2.9375$ is loose here only because the source is exactly dyadic.

**Check.** The uniform six-sided die gives $H=\log_2 6\approx2.585$, and no binary code can average fewer than 2.585 bits per symbol; a code averaging 2.585 for the dyadic source would violate the theorem since its $H$ is 1.9375.

### Common mistake

Entropy is a property of the distribution, not of a particular code, so quoting a code's average length as "the entropy" and vice versa confuses the two sides of the inequality. A second mistake is logging base $e$ while reporting bits.
