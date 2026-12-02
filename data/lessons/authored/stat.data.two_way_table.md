# Two-way tables

A two-way table classifies every case by two categorical variables at once, so each cell counts the cases holding one level of each variable.

## Reading the cells

Each interior cell counts the cases that satisfy one level of each variable. Its position names both levels. A table of 60 commuters by mode and trip length puts 14 people in the bus cell for trips over 30 minutes. Those 14 are bus riders with long trips, not all bus riders. Saying both labels before quoting a cell prevents the error.

## Row and column totals

The margins hold the one-variable counts. A row total adds across a row to give the count for that level of the row variable. A column total does the same down a column. If the bus row holds 14 and 11, the row total is 25 bus riders whatever their trip length. The grand total must equal the sum of every row and column, which is the check that catches a transcription slip.

## A worked table

Take 18 and 7 in the first row, then 12 and 23 in the second. Row totals are 25 and 35, column totals are 30 and 30; the grand total is 60. The cell 18 is therefore 30 percent of the grand total and 72 percent of its row. A percentage within a row answers a different question from a percentage within a column.

The arithmetic is trivial, but the discipline is not, because every count carries two labels.

## Worked example

A table classifies 60 people by sex and by whether they own a car:

| | owns | does not own |
|---|---:|---:|
| women | 18 | 7 |
| men | 12 | 23 |

Compute the expected count in each cell under independence and compare with the observed counts.

1. The row totals are 25 women and 35 men; the column totals are 30 owners and 30 non-owners.
2. Under independence the expected count in a cell is row total times column total divided by the grand total.
3. For women who own: \(25\times30/60=12.5\).
4. For women who do not: \(25\times30/60=12.5\).
5. For men who own: \(35\times30/60=17.5\), and for men who do not: \(17.5\).
6. The observed 18 owners among women exceeds 12.5, and the observed 23 non-owners among men exceeds 17.5, so ownership and sex are associated in this sample.

## Derivation

Independence means the joint probability factors, \(P(\text{row and column})=P(\text{row})P(\text{column})\). Multiplying by the sample size gives the expected count
\[
e_{ij}=\frac{n_{i\cdot}n_{\cdot j}}{n}.
\]
The expected counts have the same margins as the observed table, so the comparison isolates the association rather than any difference in group sizes. The Pearson statistic
\[
X^2=\sum_{ij}\frac{(o_{ij}-e_{ij})^2}{e_{ij}}
\]
sums the squared relative departures, and under independence it is approximately chi-squared with \((r-1)(c-1)\) degrees of freedom. For a \(2\times2\) table that is one degree of freedom. A large statistic means the observed cells are far from what the margins alone would produce.

### Common mistake

Independence is not the same as a causal relation. An association between sex and car ownership can be produced by a third variable such as income, and the table alone cannot separate the explanations.
