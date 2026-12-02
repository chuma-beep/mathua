# Percentiles

The kth percentile is a value below which about k percent of the data fall, so the 90th percentile of a score distribution is the mark that nine tenths of the candidates fall short of.

## The nearest-rank rule

One common definition takes the nearest rank. For \(n\) ordered values, compute \(k n / 100\), round up to a whole number and take the value at that position. With 40 ordered values the 25th percentile sits at \(0.25 \times 40 = 10\). With 37 values the 90th percentile sits at \(0.9 \times 37 = 33.3\), which rounds up to 34.

## Reading a percentile

A percentile is a position, not a percentage score. A learner at the 80th percentile scored better than about 80 percent of the group and worse than the other 20 percent; that raw score could be 62 out of 100. In a group of 250 candidates the 80th percentile is at position \(0.8 \times 250 = 200\).

## Counting below

The count below a percentile is recovered by multiplying. If 480 learners sit a test and the 35th percentile is 41 marks, then about \(0.35 \times 480 = 168\) learners scored below 41. The word about matters because ties and the rounding rule move the answer by a few cases, so a check against the raw data is worth the minute it takes.

A percentile is therefore a statement about rank in a particular sample; it should be quoted with the sample size that gave it meaning.

## Worked example

Ten ordered scores are
\[
12,\ 15,\ 18,\ 20,\ 22,\ 25,\ 28,\ 30,\ 35,\ 40.
\]
Find the 25th and 90th percentiles by the nearest-rank rule and check how many scores fall below each.

1. For the 25th percentile, \(0.25\times10=2.5\), which rounds up to 3, so the percentile is the third value, 18.
2. For the 90th percentile, \(0.9\times10=9\), so it is the ninth value, 35.
3. Two of the ten scores lie below 18, which is 20 percent rather than exactly 25 percent; with so few values the percentile can only land on an observed score.
4. Nine of the ten lie below 35, which is 90 percent, as intended.

## Derivation

The nearest-rank rule converts a proportion into a position. For \(n\) ordered values and a percentage \(k\), the target position is \(kn/100\); rounding up gives the smallest position whose value has at least \(k\) percent of the data at or below it. Formally, if \(F\) is the empirical distribution function, the percentile is
\[
\inf\{x: F(x)\ge k/100\},
\]
which is the generalised inverse of \(F\). For a continuous distribution with strictly increasing \(F\) the same definition becomes \(F^{-1}(k/100)\), and the count below the percentile is exactly \(k\) percent in the limit. In a finite sample the count can differ from \(k\) percent by up to one observation, and ties can push it further, which is why a percentile should be quoted with its sample size and its rule.

### Common mistake

A percentile is not a percentage of correct answers. Scoring 62 marks and sitting at the 80th percentile says nothing about 62 out of 100; it says that about 80 percent of that group scored lower. Comparing percentiles from two groups of different composition also compares the groups, not the candidates.
