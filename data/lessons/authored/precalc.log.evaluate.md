# Evaluating logarithms

## The definition

\(\log_a b\) is the exponent that turns \(a\) into \(b\): it is the \(x\) with \(a^x = b\). So \(\log_2 8 = 3\) because \(2^3 = 8\), and the definition is the whole method for exact values.

Reading a logarithm as "what power" is what keeps the arithmetic manageable. Treating it as a function to be computed invites a calculator where recognition would do.

## The rules

The three rules follow from the exponent rules: a product becomes a sum, a quotient a difference, and a power pulls its exponent out as a factor.

\[
\log_a(xy) = \log_a x + \log_a y, \qquad \log_a\frac{x}{y} = \log_a x - \log_a y, \qquad \log_a x^k = k\log_a x.
\]

The bases must match for any of them to apply, which is why converting to a common base is often the first step of a longer calculation.

## Common values

\(\log_a 1 = 0\) for every base, \(\log_a a = 1\), and \(\log_a a^k = k\). Those three cover most exact evaluations and are worth recognising rather than deriving each time.

A logarithm of a non-positive number is undefined over the reals, which is why the domain of a logarithmic function is restricted rather than an afterthought.

## Theorem (evaluating logarithms)

For $b>0$, $b\neq1$ and $x>0$, $\log_b x=\dfrac{\ln x}{\ln b}$, and $\log_b x$ is the exponent $y$ with $b^y=x$. In particular $\log_b b=1$, $\log_b 1=0$, and $\log_b b^y=y$.

## Proof

Let $y=\log_b x$, so $b^y=x$ by definition. Taking natural logarithms of both sides gives $y\ln b=\ln x$, hence $y=\ln x/\ln b$ since $\ln b\neq0$. The special values follow from $b^1=b$, $b^0=1$ and the definition applied to $b^y$.

## Worked example

Evaluate $\log_3 81$ and $\log_2 10$.

**Step 1.** Recognise $81=3^4$, so $\log_3 81=4$.

**Step 2.** For a value that is not an exact power, use change of base: $\log_2 10=\ln 10/\ln 2$.

**Step 3.** $\ln 10=2.302585$ and $\ln 2=0.693147$, so the quotient is $3.321928$.

**Answer.** $\log_3 81=4$ exactly and $\log_2 10\approx3.3219$.

**Check.** $2^{3.3219}=e^{3.3219\cdot0.693147}=e^{2.30259}=10.000$.

### Common mistake

Writing $\log_2 10=\ln 10-\ln 2=1.609$. Change of base is a quotient of logarithms, not a difference.
