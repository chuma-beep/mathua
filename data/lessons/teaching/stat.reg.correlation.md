# Correlation

Correlation summarises the direction and strength of a straight-line association between two quantitative variables.

## Association and sign

A positive association means that larger values of $x$ tend to go with larger values of $y$. A negative association means that larger values of $x$ tend to go with smaller values of $y$.

The correlation coefficient $r$ lies between -1 and 1. Its sign gives the direction. A value near 0 means little straight-line association.

A correlation of $r=0.9$ is a strong positive association. A correlation of $r=-0.9$ is a strong negative association. Both are equally strong, because strength depends on the distance from 0, not on the sign.

## The correlation coefficient

For paired data,

$$r = \frac{1}{n-1}\sum_{i=1}^{n}\left(\frac{x_i-\bar{x}}{s_x}\right)\left(\frac{y_i-\bar{y}}{s_y}\right).$$

Each value is converted to a standardised distance from its mean. The products are large and positive when the points lie in the same direction from their means. They are large and negative when one variable is above its mean while the other is below.

If every point lies exactly on a line with positive slope, then $r=1$. If every point lies exactly on a line with negative slope, then $r=-1$.

## Correlation is not causation

A strong correlation does not prove that one variable causes the other. Ice-cream sales and drowning deaths correlate because both rise in hot weather. The heat is a lurking variable.

Correlation also ignores curved relationships. A perfect parabola can have $r=0$ even though $y$ is completely determined by $x$. Always plot the data before trusting a single number.

## Worked example

Five pairs give $x = 1,2,3,4,5$ and $y = 2,4,5,4,5$. The means are $3$ and $4$. The centred products sum to

$$S_{xy} = (-2)(-2) + (-1)(0) + 0 + (1)(0) + (2)(1) = 6,$$

with $S_{xx} = 10$ and $S_{yy} = 6$. Therefore

$$r = \frac{6}{\sqrt{10 \cdot 6}} = \frac{6}{\sqrt{60}} = 0.775.$$

The association is positive and fairly strong, but the points are not collinear: $r$ is well below $1$.

## Derivation

Correlation is the covariance of the two standardised variables:

$$r = \frac{1}{n-1}\sum_i \left(\frac{x_i-\bar{x}}{s_x}\right)\left(\frac{y_i-\bar{y}}{s_y}\right) = \frac{S_{xy}}{\sqrt{S_{xx}S_{yy}}}.$$

The numerator measures how the two variables move together; dividing by the two spreads removes the units. The Cauchy-Schwarz inequality applied to the centred vectors gives

$$|S_{xy}| \le \sqrt{S_{xx}}\sqrt{S_{yy}},$$

so $-1 \le r \le 1$. Equality holds exactly when the centred vectors are proportional, which means the points lie on a line. The sign of the proportionality is the sign of $r$, so a perfect negative line gives $r = -1$.

In a simple regression the slope and correlation are linked by $b_1 = r\,s_y/s_x$, and the coefficient of determination is $R^2 = r^2$. Correlation is unchanged by shifting or rescaling either variable, except that multiplying one variable by a negative number flips the sign of $r$.
