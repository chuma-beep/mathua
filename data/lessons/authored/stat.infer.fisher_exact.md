# Fisher's exact test

Fisher's exact test assesses association in a two by two table by computing the probability of the observed table and of every table at least as extreme, conditional on the margins.

## Fixed margins

The test conditions on the row and column totals, so only one cell is free to vary. With 10 treated and 10 control subjects and 12 successes in all, the top-left cell determines the rest: if it holds 7 the other three cells follow. Conditioning on the margins makes the null distribution a hypergeometric one.

## The range of a cell

The free cell cannot take every value from 0 to its row total, because the margins bound it. Its lower bound is the larger of zero and the row total plus the column total minus the grand total. For a row total of 10, a column total of 12 and a grand total of 20, the cell ranges from 2 to 10.

## Why it is exact

The p-value is a sum of hypergeometric probabilities rather than an approximation, so it is valid at any sample size, including 20 subjects. The probability of a table with top-left cell a is \(\binom{10}{a}\binom{10}{12-a}/\binom{20}{12}\). For a of 9 that is \(10 \times 120/125970\), about 0.0095.

The test is exact because it enumerates rather than approximates; that is also why it is practical only while the margins stay small.

## Worked example

A trial has 8 treated and 8 control subjects, with 10 successes in total. The observed table has 6 successes among the treated and 4 among the controls. Compute the one-sided exact p-value for an association in that direction.

1. With the margins fixed, the top-left cell \(a\) has the hypergeometric distribution
\[
P(a)=\frac{\binom{8}{a}\binom{8}{10-a}}{\binom{16}{10}}.
\]
2. The observed value is \(a=6\):
\[
P(6)=\frac{\binom{8}{6}\binom{8}{4}}{\binom{16}{10}}
=\frac{28\cdot70}{8008}\approx0.2448.
\]
3. The more extreme values are \(a=7\) and \(a=8\):
\[
P(7)=\frac{8\cdot56}{8008}\approx0.0559,
\qquad
P(8)=\frac{1\cdot28}{8008}\approx0.0035.
\]
4. The one-sided p-value is the sum
\[
0.2448+0.0559+0.0035\approx0.3042.
\]
There is no evidence of an association in this direction.

## Derivation

Conditioning on both margins removes the nuisance parameters: given the row and column totals, the only random quantity is one cell, and under the null hypothesis of independence its distribution is hypergeometric. Enumerating every table at least as favourable to the alternative and summing their probabilities gives an exact p-value, valid at any sample size. The free cell is bounded below by \(\max(0,\,r+c-N)\) and above by \(\min(r,c)\), where \(r\) and \(c\) are its row and column totals and \(N\) the grand total, because the other cells cannot be negative. That is why the enumeration often has only a handful of terms. The test is conservative because the outcome is discrete, so the achievable significance levels are a discrete set rather than every value in \([0,1]\).

### Common mistake

The two-sided Fisher p-value is not always twice the one-sided value. The usual definition sums the probabilities of all tables whose probability is no greater than the observed one, which can include tables in the opposite direction.
