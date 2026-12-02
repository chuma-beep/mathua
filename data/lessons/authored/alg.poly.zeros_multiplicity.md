# Zeros and multiplicity

The multiplicity of a zero is the exponent of its factor. It controls how the graph meets the axis at that zero.

## Multiplicity from factors

If \((x-r)^m\) is a factor, then \(r\) is a zero of multiplicity \(m\). A factor with exponent 1 gives a simple zero.

An even multiplicity makes the graph touch the axis and turn around. An odd multiplicity makes it cross.

## Degree from multiplicity

The degree of a factored polynomial is the sum of its multiplicities. A factor \((x-2)^3\) contributes 3 to the degree.

Multiplying by a constant does not change the degree. Only the exponents of the variable factors matter.

## Distinct zeros

Distinct zeros are the different values of \(r\), not the exponents. A polynomial with factors \((x-1)^2(x+2)^3\) has two distinct zeros.

The graph can cross or touch the axis at each distinct zero, but the number of distinct zeros counts each location once.

Multiplicity also affects the shape near the zero: a higher odd multiplicity looks flatter before crossing, and a higher even multiplicity looks flatter before turning.

## Theorem (multiplicity controls the shape at a zero)

If $(x-r)^m$ divides $p$ but $(x-r)^{m+1}$ does not, the graph crosses the axis at $r$ when $m$ is odd and just touches it when $m$ is even.

## Proof

Near $r$ write $p(x)=(x-r)^mq(x)$ with $q(r)\neq0$. For small $h\neq0$, $p(r+h)=h^mq(r+h)$ and $q$ keeps its sign, so the sign of $p$ changes across $r$ exactly when $m$ is odd, giving a crossing, and is unchanged when $m$ is even, giving a touch.

## Worked example

**Step 1.** $p(x)=(x-1)^2(x+3)$.
**Step 2.** At $1$ the multiplicity is 2, even: touch.
**Step 3.** At $-3$ the multiplicity is 1, odd: cross.

**Answer.** touch at 1, cross at $-3$.

**Check.** $p(0.9)=(−0.1)^2(3.9)=0.039>0$ and $p(1.1)=(0.1)^2(4.1)=0.041>0$, same sign, so no crossing.

### Common mistake

assuming every zero crosses the axis.
