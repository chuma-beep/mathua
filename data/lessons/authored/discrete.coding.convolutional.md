# Convolutional codes

A convolutional code emits output bits from a sliding window of recent input bits. The encoder is a shift register, and the decoder searches a trellis for the most likely path.

## The shift register

Each input bit shifts into a register. Output bits are linear combinations of the register contents, so the code is linear but not block-aligned.

## The trellis

States are register contents. Each input bit labels a transition, and a received sequence is a path through the trellis.

## Viterbi decoding

Dynamic programming keeps the best path into each state at every time step, so the search cost grows linearly with the sequence length.

To check your understanding, shift in one bit, label states by register and keep the best path per state.

Convolutional codes spread redundancy across time rather than within a block. Viterbi decoding turns maximum-likelihood decoding into a shortest-path problem on a trellis.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the convolutional encoder is a linear map with memory)

For generator polynomials $g_1(D),\dots,g_m(D)$ of degree at most $K-1$ and an input polynomial $u(D)$, the encoder output is $(u(D)g_1(D),\dots,u(D)g_m(D))$ reduced modulo 2 coefficientwise, so the code rate is $1/m$ and the constraint length is $K$.

## Proof

The encoder is a linear time-invariant system whose state is the last $K-1$ input bits, and its impulse response is the generator vector. Multiplication of polynomials over $\mathbb F_2$ is convolution of coefficient sequences, which is exactly the sliding-window combination of current and stored input bits; reduction mod 2 keeps every output in $\mathbb F_2$. Linearity follows from distributivity of the polynomial ring, and the number of stored inputs fixes the constraint length at $K$.

## Worked example

Rate $1/2$, constraint length $K=3$, generators $g_1=1+D+D^2$ and $g_2=1+D^2$; input $u=1+D^2+D^3$ (bits $1011$).

**Step 1.** Compute $u g_1$: $(1+D^2+D^3)(1+D+D^2)=1+D+D^2+D^2+D^3+D^4+D^3+D^4+D^5$, and mod 2 the pairs cancel, leaving $1+D+D^5$.

**Step 2.** Compute $u g_2$: $(1+D^2+D^3)(1+D^2)=1+D^2+D^2+D^4+D^3+D^5=1+D^3+D^4+D^5$.

**Step 3.** Interleave the coefficients from degree 0 to degree 5: $(1,1),(1,0),(0,0),(0,1),(0,1),(1,1)$.

**Answer.** The encoded stream is $11\,10\,00\,01\,01\,11$, six output pairs from four input bits including the two flush bits.

**Check.** The weight of this codeword is $2+1+0+1+1+2=7$, which is at least the free distance 5 of this code, as it must be.

### Common mistake

Forgetting the zero flush bits truncates the last input bit's contribution, because the encoder still holds $K-1$ bits of memory; a trellis that stops early loses the tail of the codeword.
