# Continued Fractions

**Continued fraction:** \([a_0; a_1, a_2, \dots] = a_0+1/(a_1+1/(a_2+\cdots))\) with positive integer tails. Its convergents \(p_k/q_k\) are best rational approximations, and periodicity is equivalent to quadratic irrationality (Lagrange).

## Worked: 22 over 7 from 3 semicolon 7

Expand \([3; 7]\) bottom-up:
1. Start at the tail: the last entry is 7.
2. Invert and add: \(3+1/7 = 22/7\).
3. So \([3; 7] = 22/7\), matching \(\pi\) within 0.04 percent.

So truncation turns an infinite object into a fraction: convergents are just stopped expansions.

## Worked: root 2 repeats 2 forever

Show \(\sqrt{2} = [1; 2, 2, 2, \dots]\) via the regenerating remainder:
1. Split off the integer part: \(\sqrt{2} = 1+(\sqrt{2}-1)\) with remainder below 1.
2. Invert the remainder: \(1/(\sqrt{2}-1) = \sqrt{2}+1 = 2+(\sqrt{2}-1)\).
3. The same remainder recurs, so the digit 2 repeats forever.

So self-similarity forces periodicity: quadratic irrationals repeat because the remainder regenerates.

## Worked: best approximation quality

Convergents satisfy \(|x-p_k/q_k|\) below \(1/(q_k q_{k+1})\). Test \(x = \pi\) at \(22/7\) (next denominator 106):
1. Error of \(22/7\): about 0.00126.
2. Bound: \(1/(7 \cdot 106) = 1/742\), about 0.00135.
3. The error sits under the bound, as claimed.

So convergents carry certificates: each approximation ships with its own error bar.

## Theorem (convergents approximate within $1/q^2$)

Let $\alpha=[a_0;a_1,a_2,\dots]$ have convergents $p_k/q_k$ with $p_k=a_kp_{k-1}+p_{k-2}$ and $q_k=a_kq_{k-1}+q_{k-2}$. Then $p_kq_{k-1}-p_{k-1}q_k=(-1)^{k-1}$ and
$$\left|\alpha-\frac{p_k}{q_k}\right|<\frac{1}{q_k^2}.$$

## Proof

The determinant identity holds for $k=1$, where $p_1q_0-p_0q_1=a_1\cdot 0-1\cdot 1=-1$, and passing from $k$ to $k+1$ multiplies the same determinant by the recurrence, so the sign alternates and the absolute value stays 1.

Let $\alpha_k=[a_k;a_{k+1},\dots]$. Induction on the recurrence gives $\alpha=(p_k\alpha_{k+1}+p_{k-1})/(q_k\alpha_{k+1}+q_{k-1})$. Subtracting $p_k/q_k$ leaves
$$\alpha-\frac{p_k}{q_k}=\frac{(-1)^{k}(q_k\alpha_{k+1}-q_{k-1})^{-1}}{q_k},$$
and since $\alpha_{k+1}>a_{k+1}$ we have $q_k\alpha_{k+1}-q_{k-1}>q_k a_{k+1}+q_{k-1}-q_{k-1}=q_k a_{k+1}\ge q_k$. Hence the absolute error is less than $1/q_k^2$.

## Worked example

Take $\alpha=\sqrt2=[1;2,2,2,\dots]$.

**Step 1.** $p_0/q_0=1/1$, $p_1/q_1=3/2$.

**Step 2.** With all later partial quotients 2: $p_2=2\cdot3+1=7$, $q_2=2\cdot2+1=5$, so $7/5$.

**Step 3.** $p_3=2\cdot7+3=17$, $q_3=2\cdot5+2=12$, so $17/12$.

**Step 4.** Compare: $\sqrt2\approx1.41421356$ and $17/12\approx1.41666667$, an error of about $0.002453$.

**Answer.** The convergents are $1,\ \frac32,\ \frac75,\ \frac{17}{12}$, and the best of them is off by $0.00245$.

**Check.** The theorem promises an error below $1/q_3^2=1/144\approx0.00694$, and $0.00245<0.00694$.

### Common mistake

Computing $p_k=a_kp_{k-1}+p_{k-2}$ but $q_k=a_kq_{k-1}-q_{k-2}$, or starting the recurrence with $p_{-1}=1$ and forgetting that $p_0=a_0$.
