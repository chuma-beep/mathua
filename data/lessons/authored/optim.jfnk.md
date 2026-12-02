# Jacobian-free Newton-Krylov

A Newton step needs the action of the Jacobian on a vector, not the Jacobian itself. A Krylov method needs only that action, and a finite difference of the residual supplies it without forming the matrix.

## The product

The Jacobian-vector product is approximated by a directional difference of the residual. The step in that difference is small and scaled to the iterate, and no matrix is ever stored.

## The forcing term

The Krylov solve is run to a tolerance that tightens as the outer iteration converges. An inexact Newton step is sufficient near the solution, and the forcing term prevents oversolving far from it.

## Preconditioning

Without a preconditioner the Krylov iteration may stall. A cheap approximate inverse is built from a simplified Jacobian, and its quality decides whether the method is practical.

To check your understanding, difference the residual, tighten with convergence and build a cheap inverse.

Jacobian-free Newton-Krylov replaces a factorisation with a sequence of residual evaluations, and a preconditioner is what keeps the sequence short.

## Worked example

Solve \(F(x) = x^2 - 2 = 0\) by Newton-Krylov from \(x_0 = 1\), approximating the Jacobian-vector product.

**Step 1.** A Jacobian-vector product is approximated by a directional difference: \(Jv \approx (F(x + hv) - F(x))/h\). At \(x_0 = 1\), \(F(1) = -1\), and with \(h = 10^{-6}\), \(v = 1\), \(F(1+h) - F(1) = (1+h)^2 - 1 = 2h + h^2\), so \(Jv \approx 2 + h \approx 2\).

**Step 2.** The Krylov solve for \(Js = -F\) reduces to \(2s = 1\), so \(s = 0.5\).

**Step 3.** Update \(x_1 = 1 + 0.5 = 1.5\).

**Step 4.** Repeat: \(F(1.5) = 0.25\), \(J \approx 3\), step \(-0.0833\), giving \(x_2 \approx 1.4167\).

**Answer.** The iteration converges quadratically toward \(\sqrt2 \approx 1.41421\).

**Check.** \(F(1.4167) \approx 0.007\), and the next step would reduce it to about \(10^{-5}\), as expected for Newton's method.

## Derivation

Newton-Krylov methods solve the Newton system \(J s = -F\) iteratively, typically with GMRES, and never form \(J\). Each Krylov iteration needs one Jacobian-vector product, which can come from automatic differentiation or a directional finite difference, so the storage is a few vectors rather than the matrix. The outer Newton iteration converges quadratically near a solution when the inner solves are accurate enough; inexact Newton theory allows a loose inner tolerance far from the solution and tightens it as the residual falls, which is what makes the method practical for large systems.

### Common mistake

Using a fixed inner tolerance. A loose solve far away is efficient, but the same tolerance near the solution destroys the fast outer convergence; the tolerance must be tied to the current residual.
