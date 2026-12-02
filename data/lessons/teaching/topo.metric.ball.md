# Open Balls

**Open ball:** In a metric space $(X, d)$, the open ball of radius $r > 0$ around $x$ is $B(x, r) = \{y \in X : d(x, y) < r\}$. The strict inequality is what makes the ball open rather than closed.

## Distance first, then the ball

The ball is defined by the metric, so two metrics on the same set produce different balls and different open sets. In $\mathbb{R}$ the ball $B(3, 2)$ is the interval $(1, 5)$, while in $\mathbb{R}^2$ the ball of radius 5 around the origin is the disk $x^2 + y^2 < 25$.

## Worked: balls in the line and the plane

1. In $\mathbb{R}$, $d(0, 3) = 3$, so 3 lies on the boundary of $B(0, 3)$ and is not in the open ball.
2. In $\mathbb{R}^2$, $d((0,0), (3,4)) = \sqrt{9 + 16} = 5$, so $(3,4)$ is on the boundary of $B((0,0), 5)$.
3. In $\mathbb{R}$ with the usual metric, the ball of radius 2 centred at 3 is $(1, 5)$: the lower endpoint is 1 and the upper endpoint is 5.

## Why balls generate the topology

A set $U$ is open exactly when every point of $U$ has a ball around it that stays inside $U$. That is the same as saying $U$ is a union of balls: take one ball at each point, small enough to fit. This is why the collection of all balls is a basis for the metric topology.

## Theorem

**Theorem.** Let $(X,d)$ be a metric space. For every $x \in X$ and $r>0$, the open ball $B(x,r)=\{y : d(x,y)<r\}$ is an open set. Moreover $B(x,r)\subseteq B(x,s)$ whenever $r\le s$.

## Proof

Fix $y \in B(x,r)$ and set $\varepsilon = r - d(x,y) > 0$, which is positive precisely because $y$ is inside the ball. For any $z \in B(y,\varepsilon)$ the triangle inequality gives
$$ d(x,z) \le d(x,y) + d(y,z) < d(x,y) + \varepsilon = r, $$
so $z \in B(x,r)$. Hence $B(y,\varepsilon)\subseteq B(x,r)$, and since $y$ was arbitrary, every point of $B(x,r)$ has a ball around it inside $B(x,r)$: the ball is open. The inclusion claim is immediate from the definition, because $d(x,y)<r\le s$ implies $d(x,y)<s$. $\square$

## Worked example

Take $X=\mathbb{R}^2$ with $d_1((x_1,y_1),(x_2,y_2)) = |x_1-x_2|+|y_1-y_2|$ and look at $B((0,0),1)$.

**Step 1.** A point $(x,y)$ lies in the ball exactly when $|x|+|y|<1$.

**Step 2.** That inequality describes the open diamond with corners $(1,0)$, $(0,1)$, $(-1,0)$ and $(0,-1)$.

**Step 3.** Check the proof on a boundary-ish point: take $y=(0.6,0.3)$. Then $d(0,y)=0.9$, so $\varepsilon = 0.1$, and every point within $0.1$ of $y$ still satisfies $|x|+|y|<1$.

**Answer.** The unit ball of $d_1$ is the open diamond, and it is open because each of its points has room to spare.

**Check.** With the Euclidean metric the same computation gives the open disc; with $d_\infty$ it gives the open square $(-1,1)^2$. All three are open, as the theorem requires.

### Counterexample

Closed balls are not the closures of open balls in general. On $\mathbb{R}$ let $d(x,y)=\min(|x-y|,1)$. Then $B(0,1)=(-1,1)$, whose closure is $[-1,1]$, but the closed ball $\{y : d(0,y)\le 1\}$ is all of $\mathbb{R}$, since $d$ never exceeds $1$. So "closed ball" is a metric notion that does not agree with "closure of the open ball" unless the metric has extra structure.
