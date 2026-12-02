# k-Means Clustering

**k-means:** Choose $k$ centres, assign each point to the nearest centre, move each centre to the mean of its points, and repeat until the assignments stop changing. It partitions the data into $k$ clusters without using labels.

## Assign, then move the centroid

Each iteration has two steps. Assignment uses squared Euclidean distance, so a point belongs to the centre it is closest to. The update replaces each centre by the coordinate-wise mean of its assigned points. Both steps can only decrease the within-cluster sum of squares, so the loop terminates.

## Worked: one centroid update

1. Points $(1, 1)$, $(3, 5)$ and $(5, 3)$ are assigned to one cluster.
2. The x-coordinate is $(1 + 3 + 5)/3 = 3$.
3. The y-coordinate is $(1 + 5 + 3)/3 = 3$, so the new centroid is $(3, 3)$.

## Choosing k and when k-means fails

The number of clusters is a hyperparameter chosen by validation or an elbow plot, not by the algorithm. k-means assumes clusters are roughly spherical and similarly sized, and it converges to a local optimum that depends on initialization, which is why k-means++ spreads the starting centres.

## Theorem (Lloyd algorithm decreases the k-means objective monotonically)

The objective $\sum_i\|x_i-\mu_{c(i)}\|^2$ decreases at each of the two steps: assigning each point to the nearest centroid cannot increase the sum, and moving each centroid to the mean of its assigned points minimises that cluster's contribution.

## Proof

For fixed centroids the optimal assignment is independently per point, so choosing the nearest is optimal. For fixed assignments the objective separates over clusters, and each cluster's term $\sum_{i\in C}\|x_i-\mu\|^2$ is minimised at the mean, since the derivative is $2(|C|\mu-\sum x_i)$. Both steps therefore never increase the objective, which is bounded below, so the algorithm converges to a local minimum.

## Worked example

**Step 1.** Points $1,2,3,10$ on a line, $k=2$, initial centroids $1$ and $10$.
**Step 2.** Assignment: $\{1,2,3\}$ and $\{10\}$.
**Step 3.** New centroids $2$ and $10$; the assignment is unchanged, so the algorithm stops.

**Answer.** clusters $\{1,2,3\}$ and $\{10\}$ with centroids $2$ and $10$.

**Check.** The objective is $(1-2)^2+0+(1)^2+0=2$, a local minimum for this initialisation; starting from $2$ and $3$ would give the same partition.

### Common mistake

reporting the k-means objective without restarts; a single run can land in a bad local minimum, which is why k-means++ and multiple restarts are used.
