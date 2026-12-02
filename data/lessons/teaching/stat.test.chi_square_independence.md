# The chi-square test of independence

The chi-square test of independence asks whether two categorical variables are associated in a population.

## Two categorical variables

Arrange the counts in a contingency table. Rows are one variable and columns are the other. Each cell contains the number of cases in that row-column combination.

The hypotheses are:

- $H_0$: the two variables are independent.
- $H_a$: the two variables are associated.

The test compares the observed counts with the counts we would expect if the variables were independent.

## Expected counts and degrees of freedom

For a cell in row $i$ and column $j$,

$$E_{ij} = \frac{(\text{row total}_i)(\text{column total}_j)}{\text{grand total}}.$$

A table with $r$ rows and $c$ columns has

$$df = (r-1)(c-1)$$

degrees of freedom. A $3 \times 2$ table therefore has $(3-1)(2-1)=2$ degrees of freedom.

## Cell contributions

The test statistic is

$$\chi^2 = \sum \frac{(O-E)^2}{E}.$$

Each cell contributes its squared gap from expectation, divided by the expected count. Large contributions are evidence against independence.

The test requires expected counts that are not too small. A common rule is that every expected count should be at least 5. When that fails, combine categories or use an exact test.

## Worked example

A sample of $100$ students is classified by whether they take mathematics and whether they take science. The counts are $30$ taking both, $10$ taking mathematics only, $20$ taking science only and $40$ taking neither.

The row totals are $40$ and $60$; the column totals are $50$ and $50$. Under independence the expected count in a cell is row total times column total divided by $100$, giving $20, 20, 30, 30$.

The contributions are

$$\frac{(30-20)^2}{20} = 5, \quad \frac{(10-20)^2}{20} = 5, \quad \frac{(20-30)^2}{30} = 3.33, \quad \frac{(40-30)^2}{30} = 3.33,$$

so $\chi^2 = 16.67$ on $(2-1)(2-1) = 1$ degree of freedom. The p-value is below $0.001$, strong evidence of association.

## Derivation

Under independence, $P(\text{row } i \text{ and column } j) = P(\text{row } i)P(\text{column } j)$. The marginal probabilities are estimated by $r_i/N$ and $c_j/N$, so the expected count in cell $(i,j)$ is

$$E_{ij} = N\cdot\frac{r_i}{N}\cdot\frac{c_j}{N} = \frac{r_i c_j}{N}.$$

The Pearson statistic is

$$X^2 = \sum_{i,j}\frac{(O_{ij} - E_{ij})^2}{E_{ij}}.$$

Each standardised cell residual $(O_{ij} - E_{ij})/\sqrt{E_{ij}}$ is approximately standard normal for large expected counts, so the sum of squares is approximately chi-square. The degrees of freedom are not $rc$, because the row and column totals are fixed by the observed margins. Estimating $r-1$ row proportions and $c-1$ column proportions leaves

$$df = rc - (r-1) - (c-1) - 1 = (r-1)(c-1).$$

The approximation needs adequate expected counts, commonly at least $5$ per cell. Small counts make the chi-square reference too light-tailed, and exact or Monte Carlo tests are safer. For a $2 \times 2$ table, Yates' continuity correction subtracts $0.5$ from each absolute gap before squaring.
