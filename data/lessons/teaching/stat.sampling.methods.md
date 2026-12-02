# Sampling methods

A sample is a subset of a population. The sampling method determines whether the sample can support a general claim about the whole population.

## Simple and systematic samples

A simple random sample gives every unit the same chance of selection and makes selections independent.

A systematic sample selects every $k$th unit from a list after a random start. If the list has $N$ units, the sampling interval is often $k=N/n$. The number selected is about $N/k$.

Systematic sampling is easy to administer. It can fail when the list has a repeating pattern that matches the interval.

## Cluster samples

A cluster sample divides the population into clusters, selects whole clusters at random and studies every unit inside the selected clusters.

If each cluster has $m$ units and the design selects $c$ clusters, the sample size is $cm$. Cluster sampling is cheap when the clusters are already grouped geographically.

It usually has a larger design effect than simple random sampling because units inside a cluster tend to be similar.

## Stratified samples

A stratified sample divides the population into strata and samples inside every stratum. Proportional allocation matches each stratum's share of the sample to its share of the population.

If a stratum is one quarter of the population and the sample size is 120, the stratum contributes 30 units.

Stratification can improve precision when the strata are more homogeneous than the population. It differs from cluster sampling: strata are all sampled, while clusters are sampled as whole groups.

## Worked example

A population of $2000$ splits into $1200$ urban and $800$ rural residents. A proportional stratified sample of $100$ takes

$$n_{\text{urban}} = 100\cdot\frac{1200}{2000} = 60, \qquad n_{\text{rural}} = 100\cdot\frac{800}{2000} = 40.$$

A cluster design instead lists $40$ villages of $25$ residents each and selects $6$ villages, studying all $150$ residents in them. If the intraclass correlation within a village is $\rho = 0.1$, the design effect is

$$1 + (m-1)\rho = 1 + 24(0.1) = 3.4,$$

so the $150$ clustered observations carry about as much information as $150/3.4 \approx 44$ independent ones.

A systematic sample from a list of $500$ with $n = 25$ uses interval $k = 500/25 = 20$. A random start of $7$ selects units $7, 27, 47, \dots, 487$.

## Derivation

For a simple random sample of size $n$ from $N$, the variance of the mean is

$$\operatorname{Var}(\bar{y}) = \frac{\sigma^2}{n}\left(1 - \frac{n}{N}\right).$$

Stratified sampling with weights $W_h = N_h/N$ and sample sizes $n_h$ gives

$$\operatorname{Var}(\bar{y}_{st}) = \sum_h W_h^2\,\frac{\sigma_h^2}{n_h}\left(1 - \frac{n_h}{N_h}\right).$$

Under proportional allocation $n_h = nW_h$, the leading term becomes $\frac{1}{n}\sum_h W_h\sigma_h^2$. By the law of total variance, $\sigma^2 = \sum_h W_h\sigma_h^2 + \sum_h W_h(\mu_h - \mu)^2$, so the stratified variance is smaller than the simple random variance whenever the stratum means differ. Stratification pays exactly when the strata are internally homogeneous.

For equal-sized clusters of size $m$ with intraclass correlation $\rho$, the variance of the mean is inflated by

$$\operatorname{deff} = 1 + (m-1)\rho.$$

Positive correlation inside a cluster means the second unit adds little information, so the effective sample size is $cm/\operatorname{deff}$. Systematic sampling is close to simple random sampling when the list order is unrelated to the variable, and can be much worse when a periodic pattern aligns with $k$.
