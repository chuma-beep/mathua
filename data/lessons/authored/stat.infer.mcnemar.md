# McNemar's test

McNemar's test compares two matched binary measurements by looking only at the pairs that disagree, since the pairs that agree carry no information about a change.

## Paired binary data

Each subject is measured twice, before and after a treatment, with each measurement yes or no. The data form a two by two table of pairs: both yes, yes then no, no then yes and both no. With 80 subjects, suppose 30 are yes on both occasions, 8 are yes then no, 22 are no then yes and 20 are no on both. The 50 agreeing pairs say nothing about the direction of change.

## Discordant pairs

Only the 8 and the 22 are discordant. They are the whole evidence. Under the null hypothesis of no change each discordant pair is equally likely to fall in either cell, so the 30 pairs split like 30 fair coin tosses. The expected count in each discordant cell is 15, while an observed 8 against 22 is 7 away from it.

## The test statistic

The statistic is \(\chi^2 = (b-c)^2/(b+c)\), with b and c the discordant counts, compared against a chi-square distribution on 1 degree of freedom. Here \((8-22)^2/30 = 196/30\), about 6.53, which exceeds the 3.84 critical value at the 5 percent level. When the discordant total is below about 25, the exact binomial version is preferred, because the chi-square approximation is then poor.

The design is the point: pairing removes between-subject variation; the test asks only whether the disagreements lean one way.

## Worked example

In a study of 120 subjects measured before and after a campaign, 70 agree on both occasions, 10 change from yes to no and 30 change from no to yes. Test for a change at the 5 percent level.

1. The discordant counts are \(b=10\) and \(c=30\), so there are 40 discordant pairs.
2. The statistic is
\[
\chi^2=\frac{(b-c)^2}{b+c}=\frac{(10-30)^2}{40}=\frac{400}{40}=10.
\]
3. The 5 percent critical value for one degree of freedom is 3.84, and \(10>3.84\), so the null hypothesis of no change is rejected.
4. The evidence points to more no-to-yes changes than yes-to-no changes.

## Derivation

Condition on the number of discordant pairs. Under the null hypothesis of no systematic change, each discordant pair is equally likely to favour either direction, independently of the others. Hence \(b\), the count in one discordant cell, is binomial with \(n=b+c\) trials and probability \(1/2\). The standardised difference is
\[
\frac{b-(b+c)/2}{\sqrt{(b+c)/4}}=\frac{b-c}{\sqrt{b+c}},
\]
whose square is the McNemar statistic
\[
\chi^2=\frac{(b-c)^2}{b+c}.
\]
By the central limit theorem this square is approximately chi-square with one degree of freedom when the discordant total is large enough. The agreeing pairs cancel from the difference and therefore carry no information about the direction of change, which is why they are excluded.

### Common mistake

The test uses only the discordant pairs, so a large study with few discordant pairs has little power however many subjects it enrols. With fewer than about 25 discordant pairs an exact binomial test is preferable to the chi-square approximation.
