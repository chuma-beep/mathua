# Cumulative frequency tables

A cumulative frequency table adds the counts of a frequency table as it goes, so each entry gives the number of observations at or below that class boundary.

## Running totals

A cumulative frequency is a running total, not a separate count. Take classes with frequencies 4, 7, 9 and 5. The cumulative entries are 4, 11, 20 and 25. Each entry repeats the previous one plus the next frequency, so the last entry equals the number of observations.

## Finding a total

The final cumulative entry is the sample size, which makes the table a check on every earlier step. If a table of 25 observations ends at 23, two observations have been dropped or misread. The total also locates the median: for 25 observations the median is the value at position 13, which falls in the third class with cumulative entry 20.

## Recovering a class

Subtract consecutive cumulative entries to recover a frequency that was lost. If the entries at the second and third boundaries are 11 and 20, the third class holds \(20 - 11 = 9\) observations. The same subtraction recovers every class except the first, whose frequency is its own cumulative entry. A gap of zero is a legitimate empty class.

Cumulative counts are cheap to build and cheap to audit, which is why they appear wherever a distribution has to be read quickly.

## Worked example

The classes \([0,10)\), \([10,20)\), \([20,30)\) and \([30,40)\) have frequencies \(4, 7, 9, 5\). Build the cumulative table, state the sample size and locate the median class.

1. The running totals are
\[
4,\quad 4+7=11,\quad 11+9=20,\quad 20+5=25.
\]
2. The last entry gives \(n=25\), which matches the sum of the frequencies.
3. The median is the value at position \((25+1)/2=13\).
4. Position 13 lies after the cumulative entry 11 and at or before 20, so the median lies in the class \([20,30)\).

## Derivation

Let \(f_k\) be the frequency of class \(k\). The cumulative frequency is the partial sum
\[
F_k=\sum_{j=1}^{k} f_j,
\]
so \(F_k-F_{k-1}=f_k\) recovers each class count and \(F_K=n\) for the last class. Because the observations are ordered by class, the median is the observation at position \((n+1)/2\), and the first class whose cumulative entry reaches that position contains it. Within the class the position can be interpolated linearly, which assumes the observations are spread evenly across the interval. The same running total gives any quantile by choosing the corresponding position.

### Common mistake

Cumulative frequencies never decrease, so a table that goes down contains an arithmetic slip. Confusing the cumulative entry with the class frequency double counts every earlier class.
