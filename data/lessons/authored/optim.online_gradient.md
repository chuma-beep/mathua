# Online gradient descent

Online gradient descent makes one step per arriving example and is judged by regret against the best fixed point.

## Regret

After many rounds the regret is the total loss minus the loss of the best fixed decision. A sublinear regret means the average gap vanishes.

## The bound

With a diminishing step proportional to one over the square root of the round count the regret grows as that square root for convex losses. The bound needs no distributional assumption.

## Static versus dynamic

A static comparator is one fixed point. A dynamic comparator changes with time and admits a larger regret.

To check your understanding, compute a regret, evaluate a root step and pick a comparator.

Online learning changes the question from convergence to regret, and the step schedule answers it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Run online gradient descent on losses \(f_t(w)=\tfrac12(w-z_t)^2\) with \(z=(1,3,2)\), steps \(0.5\).

**Step 1. First loss.** \(w_1=0-0.5(0-1)=0.5\).

**Step 2. Second loss.** \(w_2=0.5-0.5(0.5-3)=1.75\).

**Step 3. Third loss.** \(w_3=1.75-0.5(1.75-2)=1.875\).

**Step 4. Regret.** The cumulative loss is \(0.125+1.5625+0.0156=1.70\), and the best fixed \(w\) in hindsight is the mean \(2\), with loss \(3\cdot0+...\), about \(0.67\).

**Answer.** The regret is about \(1.03\) after three steps, consistent with the bound of order \(\sqrt T\).

**Check.** With steps \(1/\sqrt t\) the iterates move more slowly but the bound holds for every sequence, not just this one.

## Theorem

For convex losses with bounded gradients, online gradient descent with \(\eta_t=1/\sqrt t\) has regret \(O(\sqrt T)\). The bound is worst case, and it is attained by adversarial sequences but not by typical data.

### Common mistake

Comparing online regret with the best dynamic sequence. The comparator is one fixed point chosen with hindsight, and a changing comparator changes the benchmark entirely.
