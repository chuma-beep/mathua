# Cook's distance

Cook's distance measures how much the fitted values of a regression change when one observation is removed, so it ranks observations by influence.

## Influence of one point

An observation is influential when deleting it moves the fitted line noticeably, which is not the same as being an outlier. A point with a large residual but little leverage moves nothing, while a point with a modest residual at the edge of the predictor range can move everything. Cook's distance combines the two, weighting the residual by the leverage \(h_i\) through \(D_i = r_i^2 h_i/(p(1-h_i)^2)\), with p the number of parameters.

## The 4/n cutoff

A common rule flags observations with \(D_i\) above \(4/n\). For 50 observations the threshold is \(4/50 = 0.08\), a small number that is easy to exceed and is meant to prompt inspection rather than deletion. The threshold is a screening device rather than a test, so it says nothing about whether the observation is wrong.

## A worked check

With 40 observations the cutoff is \(4/40 = 0.1\). Suppose one point has leverage 0.2, a standardised residual of 2 and the model has 2 parameters. Then \(D = 4 \times 0.2/(2 \times 0.64) = 0.8/1.28 = 0.625\), more than six times the cutoff, so the point is worth examining. Dropping it and refitting shows the change in the slope, which is the number a reader needs.

A large distance is a question about the data rather than a verdict, so the answer belongs in the report beside the fitted model.

## Derivation

Let $\hat{y}_j$ be the fitted value from the full data and $\hat{y}_j^{(i)}$ the fitted value after deleting observation $i$. A leave-one-out identity gives

$$\hat{y}_j - \hat{y}_j^{(i)} = \frac{h_{ji}\,\hat{e}_i}{1 - h_{ii}},$$

where $h_{ji}$ is the $(j,i)$ entry of the hat matrix and $h_{ii}$ is the leverage of the deleted point. The change in the whole fitted vector therefore has squared length

$$\sum_j \left(\hat{y}_j - \hat{y}_j^{(i)}\right)^2 = \frac{\hat{e}_i^2}{(1-h_{ii})^2}\sum_j h_{ji}^2 = \frac{\hat{e}_i^2\,h_{ii}}{(1-h_{ii})^2},$$

using the identity $\sum_j h_{ji}^2 = h_{ii}$, which follows from $H^2 = H$.

Cook's distance scales that change by the model's mean squared error:

$$D_i = \frac{\sum_j (\hat{y}_j - \hat{y}_j^{(i)})^2}{p\,s^2} = \frac{r_i^2\,h_{ii}}{p\,(1-h_{ii})^2},$$

where $r_i = \hat{e}_i/s$ is the residual in standard-error units and $p$ is the number of parameters. The formula shows the two ingredients: a large residual raises $D_i$, and a large leverage raises it further through the $h_{ii}/(1-h_{ii})^2$ factor. A point with high leverage and a small residual can still be influential, and a large residual at low leverage usually is not.

The $4/n$ cutoff is a heuristic screening level, not a significance test. It flags roughly the observations whose deletion would move the fit by a noticeable fraction of the residual scale, and the appropriate response is to refit without the point and report how much the coefficients move.
