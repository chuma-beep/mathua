# The inverse logistic function

The logistic function maps a real input into the interval between zero and one. Its inverse is the logit, which returns the original input.

## The logit

The logit of p is ln of p divided by one minus p. It is defined only for probabilities strictly between zero and one. The logit is positive above one half and negative below it.

## Inverting the logistic

Set p equal to the logistic value and solve for the input. The exponential form isolates the odds. Taking a logarithm gives the original input back.

## The restricted range

The logistic never reaches zero or one. The logit therefore has no value at the endpoints. A probability of one half gives a logit of zero.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (inverting the logistic curve)

For $0<N<L$, the logistic $N=L/(1+Ae^{-kt})$ inverts to
$$t=\frac{1}{k}\ln\frac{AN}{L-N},$$
and the inverse is increasing in $N$ with derivative $\frac{L}{kN(L-N)}$.

## Proof

From $N=L/(1+Ae^{-kt})$ get $1+Ae^{-kt}=L/N$, so $Ae^{-kt}=(L-N)/N$ and $e^{-kt}=(L-N)/(AN)$. Taking logarithms gives $-kt=\ln\frac{L-N}{AN}$, hence the stated formula. Differentiating $t$ with respect to $N$: $\frac{d}{dN}\ln\frac{AN}{L-N}=\frac{1}{N}+\frac{1}{L-N}=\frac{L}{N(L-N)}$, then divide by $k$.

## Worked example

$L=1000$, $A=9$, $k=0.4$; when is the population 900?

**Step 1.** $\frac{L-N}{AN}=\frac{100}{8100}=0.0123457$.

**Step 2.** $\ln 81=4.394449$.

**Step 3.** $t=4.394449/0.4=10.986$ years.

**Answer.** About 11.0 years.

**Check.** $N(10.986)=1000/(1+9e^{-4.3944})=1000/(1+9(0.012346))=1000/1.11111=900.0$.

### Common mistake

Dropping the factor $A$, which yields $t=\frac1k\ln\frac{N}{L-N}=5.49$ instead of 10.99, exactly the inflection time for $N=L/2$ rather than the time to reach 900.

## Theorem (the logit of a logistic curve is linear)

For the logistic $N=L/(1+Ae^{-kt})$ with $0<N<L$,
$$\ln\frac{N}{L-N}=kt-\ln A,$$
so a plot of the logit against $t$ is a straight line of slope $k$.
