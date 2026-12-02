# Binary Quadratic Forms

## The Discriminant

A binary quadratic form is an expression a x squared plus b x y plus c y squared with integer coefficients. Its discriminant is b squared minus four a c. The discriminant is unchanged by a change of variables with determinant one, so it classifies forms into equivalence classes.

## Definite and Indefinite Forms

The sign of the discriminant and the sign of the leading coefficient determine the shape of the form. A negative discriminant with positive leading coefficient gives a positive definite form, whose values are always nonnegative and vanish only at the origin. A positive discriminant gives an indefinite form, whose values take both signs.

## Evaluating a Form

Evaluating a form at an integer pair is the concrete operation behind representation problems. Asking whether an integer is represented by a form is asking whether a certain quadratic equation has integer solutions. The discriminant controls which primes can appear, which is the bridge from forms to quadratic reciprocity.

## Theorem (discriminant and reduction)

A binary quadratic form $f(x,y)=ax^2+bxy+cy^2$ has discriminant $\Delta=b^2-4ac$, invariant under the change of variables $(x,y)\mapsto(\alpha x+\beta y,\gamma x+\delta y)$ with $\alpha\delta-\beta\gamma=\pm1$. Forms of negative discriminant fall into finitely many equivalence classes, each with a reduced representative satisfying $|b|\le a\le c$ (and $b\ge0$ when $|b|=a$ or $a=c$).

## Proof

Invariance is a computation: substituting and collecting coefficients gives $b'^2-4a'c'=(\alpha\delta-\beta\gamma)^2(b^2-4ac)$.

For negative discriminant, fixing $\Delta<0$ bounds the coefficients: $4ac=b^2-\Delta\ge-\Delta$ and $a>0$, so $a$ is bounded below by $\sqrt{|\Delta|/4}$; repeatedly replacing $f$ by the equivalent form with $|b|\le a$ (the reduction step $b\mapsto b-2ka$) decreases $a$ while keeping $a\le c$, and the process stops because $a$ is a positive integer bounded below.

## Worked example

Reduce $f(x,y)=2x^2+5xy+3y^2$.

**Step 1.** $\Delta=25-4\cdot2\cdot3=1$. Positive discriminant means an indefinite form.

**Step 2.** It factors over the rationals: $2x^2+5xy+3y^2=(2x+3y)(x+y)$, so it represents 0 nontrivially.

**Step 3.** For contrast take $g=x^2+xy+y^2$ with $\Delta=1-4=-3$, reduced since $|b|=1\le a=1\le c=1$, and $h=x^2+y^2$ with $\Delta=-4$, representing 1, 2, 4, 5, 8, 9, 10.

**Answer.** $f$ is indefinite and splits; $g$ and $h$ are distinct reduced definite forms, with $h$ representing exactly the sums of two squares.

**Check.** $g(1,0)=1$, $h(1,1)=2$; $f(1,-1)=2-5+3=0$, confirming the factorisation.

### Common mistake

Assuming $\Delta$ identifies a form uniquely: many inequivalent forms share a discriminant, which is why the class number is interesting.
