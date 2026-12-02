# Missing-data mechanisms and imputation

Missing data can distort an analysis. The mechanism determines whether a correction is possible.

## Identify the missingness mechanism

MCAR means missingness is independent of the data. MAR means it depends on observed variables. MNAR means it depends on the missing value itself.

## Impute a value

Mean imputation replaces a missing value by the observed mean. It preserves the sample size but shrinks variance. Multiple imputation adds the uncertainty back.

## Measure the bias

Compare the complete-case estimate with the imputed estimate. A large difference signals that the missingness is informative. The direction of the bias depends on the mechanism.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Worked example

Six measurements are planned but one is missing. The five observed values are \(9, 10, 11, 12, 13\), with mean 11. Impute the missing value by the observed mean and compare the resulting variance with the complete-case variance of the five values.

1. The observed mean is \((9+10+11+12+13)/5=55/5=11\).
2. Mean imputation fills the sixth value with 11, so the completed mean is still 11.
3. The sum of squared deviations of the five observed values about 11 is
\[
4+1+0+1+4=10.
\]
4. The imputed value sits exactly at the mean, so it adds nothing to that sum.
5. The completed sample variance with denominator \(6-1=5\) is \(10/5=2\), while the complete-case variance with denominator \(5-1=4\) is \(10/4=2.5\). Imputation has shrunk the variance by 20 percent.

## Derivation

Let \(n-m\) values be observed with mean \(\bar{x}_o\) and sum of squared deviations \(SS_o\), and let the \(m\) missing values be replaced by \(\bar{x}_o\). The completed mean is
\[
\frac{(n-m)\bar{x}_o+m\bar{x}_o}{n}=\bar{x}_o,
\]
so the mean is preserved. Each imputed value contributes zero to the sum of squared deviations, so the completed sum is still \(SS_o\), but it is divided by \(n-1\) instead of \((n-m)-1\). The ratio
\[
\frac{SS_o/(n-1)}{SS_o/(n-m-1)}=\frac{n-m-1}{n-1}
\]
is below one, so the variance is biased downward and any standard error built from it is too small. The missingness mechanism decides whether the mean is even the right target: under MCAR the observed mean is unbiased, under MAR it is unbiased only within the relevant observed strata and under MNAR no correction from the observed data alone can be guaranteed. Multiple imputation repairs the variance by drawing several plausible values, analysing each completed set and combining the results with the between-imputation variability added back.

### Common mistake

Filling every gap with the mean preserves the sample size but not the spread, so a confidence interval computed from the completed data is too narrow. Deleting incomplete cases is not automatically safer: complete-case analysis is unbiased under MCAR but can be badly biased under MAR when the deletion is related to an observed variable.
