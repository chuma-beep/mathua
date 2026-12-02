# The trimmed mean

A trimmed mean discards a fixed share of the largest and smallest observations before averaging what remains, so a few extreme values cannot drag the average far.

## Why trim

An ordinary mean gives every observation the same leverage, so one outlier can move it a long way. Nine measurements near 20 with a single reading of 900 have a mean of 108, while the median is 20. A trimmed mean sits between the two, keeping more information than the median because it averages the values near the centre.

## Removing the extremes

A 10 percent trimmed mean removes the same count from both ends, not 10 percent of each tail independently. With 20 ordered values, 10 percent is 2 values, so drop the smallest 2 and the largest 2 and average the remaining 16. With 25 values the calculation gives 2.5, which must be rounded; the rounding rule changes the answer.

## The trimmed average

Take the ordered values 4, 8, 9, 11, 12, 13, 15 and 60. Dropping the smallest and the largest leaves 8, 9, 11, 12, 13 and 15, whose sum is 68 and whose mean is \(68/6 = 11.33\). The untrimmed mean is \(132/8 = 16.5\), pulled upward by the 60, so reporting both states how much the extreme value mattered.

Trimming is a decision about which data to ignore, so the share trimmed belongs in the report rather than in a footnote.

## Worked example

Ten ordered measurements are
\[
2,\ 5,\ 6,\ 7,\ 8,\ 9,\ 10,\ 11,\ 12,\ 40.
\]
Compute the 10 percent trimmed mean by removing one value from each end, and compare it with the untrimmed mean.

1. Ten percent of ten is one, so remove the smallest value 2 and the largest value 40.
2. The remaining eight values are \(5,6,7,8,9,10,11,12\), whose sum is 68.
3. The trimmed mean is \(68/8=8.5\).
4. The untrimmed sum is 110, so the untrimmed mean is 11. The single value 40 has pulled the mean up by 2.5.

## Derivation

A symmetric \(\alpha\)-trimmed mean removes the \(g=\lfloor \alpha n\rfloor\) smallest and the \(g\) largest observations and averages the rest:
\[
\bar{x}_\alpha=\frac{1}{n-2g}\sum_{i=g+1}^{n-g}x_{(i)}.
\]
The trimming count is a share of the whole sample applied to each tail, not a share of each tail separately; confusing the two doubles the amount removed. The estimator interpolates between the mean at \(\alpha=0\) and the median at \(\alpha\to1/2\). Its breakdown point is \(\alpha\), because more than a fraction \(\alpha\) of contamination can move a trimmed value, and its influence function is bounded, so no single observation can move it without limit. The choice of \(\alpha\) trades robustness for efficiency: a larger trim resists more contamination but discards more information when the data are clean. Because the trimmed mean is not a linear function of the data, its standard error is usually obtained by the bootstrap or by a winsorised variance estimate.

### Common mistake

The trimmed mean is not the mean of the values inside the fences of a box plot. The fences depend on the quartiles and the sample, while the trim removes a fixed count chosen in advance. Report the share trimmed, since 5 percent and 20 percent trimming can answer different questions.
