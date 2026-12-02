# Pisano Periods

**Pisano period:** The Fibonacci sequence reduced modulo $n$ is periodic, and because the pair $(F_k, F_{k+1})$ determines the rest, it is periodic from the start. The Pisano period $\pi(n)$ is the smallest $k > 0$ with $F_k \equiv 0$ and $F_{k+1} \equiv 1 \pmod n$.

## Fibonacci modulo n

The pair of consecutive values is the state. There are only $n^2$ possible pairs, so the sequence must repeat; the pair $(0,1)$ is the start, so the first return to it closes the period. The state view also explains why the period is finite and why it can be found by iteration.

## Worked: periods modulo 2, 5 and 6

1. Modulo 2 the pairs are $(0,1)$, $(1,1)$, $(1,0)$, $(0,1)$, so $\pi(2) = 3$.
2. Modulo 5 the pair returns after 20 steps, so $\pi(5) = 20$.
3. Modulo 6 the period is the least common multiple of the periods modulo 2 and 3, which is 24.

## Why the period exists

The Fibonacci recurrence is deterministic on the finite set of pairs modulo $n$, so every orbit is eventually periodic. Because the transition $(a,b) \mapsto (b,a+b)$ has determinant $-1$, which is a unit modulo $n$, it is invertible, so the orbit is purely periodic. The period divides $n^2$, and in practice it is much smaller.

## Theorem (the Fibonacci sequence is periodic modulo $n$)

For every $n\ge 1$ the pair $(F_{k},F_{k+1})$ is eventually periodic mod $n$, and because the recursion is invertible ($F_{k-1}=F_{k+1}-F_{k}$) the sequence returns to $(0,1)$; the Pisano period $\pi(n)$ is that return time. For a prime $p\neq 5$, $\pi(p)$ divides $p-1$ when $5$ is a quadratic residue mod $p$ and divides $2(p+1)$ otherwise.

## Proof

There are only $n^{2}$ pairs mod $n$, so some pair repeats; by invertibility the sequence is purely periodic from the start, and the first repeat of $(0,1)$ defines $\pi(n)$. For the prime case, Binet's formula $F_{k}=(A^{k}-B^{k})/\sqrt5$ holds in $\mathbb F_{p^{2}}$ with $A,B$ the roots of $x^{2}=x+1$; when $5$ is a square the roots lie in $\mathbb F_{p}$ and have orders dividing $p-1$, and when it is not they are conjugate over $\mathbb F_{p^{2}}$ with $AB=-1$, giving period dividing $2(p+1)$.

## Worked example

Compute $\pi(10)$.

**Step 1.** Reduce Fibonacci mod $10$: $0,1,1,2,3,5,8,3,1,4,5,9,4,3,7,0,7,7,4,1,5,6,1,7,8,5,3,8,1,9,0,9,9,8,7,5,2,7,9,6,5,1,6,7,3,0,3,3,6,9,5,4,9,3,2,5,7,2,9,1,0,1$.

**Step 2.** The pair $(0,1)$ first recurs at index $60$; the entries $F_{60}\equiv 0$ and $F_{61}\equiv 1$ confirm it.

**Answer.** $\pi(10)=60$.

**Check.** $10=2\cdot 5$ and $\pi(2)=3$, $\pi(5)=20$; the period of a product is the least common multiple when the moduli are coprime, and $\operatorname{lcm}(3,20)=60$.

### Common mistake

Assuming $\pi(n)=n$; for $n=10$ the period is $60$, and for $n=6$ it is $24$, far larger than $n$. Another error is ignoring that the very first repeat of a single term need not align with the pair.
