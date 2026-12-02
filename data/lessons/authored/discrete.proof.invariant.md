# Loop invariants

A loop invariant is a statement true before the loop, preserved by every iteration, and strong enough at exit to prove the postcondition. It is the standard tool for proving iterative algorithms correct.

## Initialisation

The invariant must hold before the first iteration. For a search over an array, the interval bounds start at the full array.

## Preservation

Assuming the invariant before an iteration, the body must restore it afterwards. This is the inductive step of the correctness proof.

## Termination

At exit the invariant and the negation of the loop guard together imply the postcondition. A separate argument shows the loop terminates.

To check your understanding, state the invariant, assume before the body and combine with the exit guard.

An invariant is an induction hypothesis carried through the loop. Initialisation is the base case, preservation is the step, and exit combines the invariant with the guard.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (invariant argument)

Let a move preserve a quantity $I$ that takes different values on a start and a target configuration. Then the target is unreachable from the start.

## Proof

By induction on the number of moves: $I$ equals its initial value after zero moves, and each move leaves $I$ unchanged, so after $k$ moves $I$ still has the initial value. If $I(\text{target})\neq I(\text{start})$, no finite sequence of moves reaches the target.

## Worked example

An $8\times 8$ board has two opposite corners removed, leaving 62 squares. Can it be tiled by $31$ dominoes?

**Step 1.** Colour the board like a chessboard: 32 light and 32 dark squares.

**Step 2.** Every domino covers one light and one dark square, so any tiling of a region with $L$ light and $D$ dark squares needs $L=D$.

**Step 3.** Opposite corners have the same colour, so removing them leaves $30$ of one colour and $32$ of the other.

**Answer.** $30\neq32$, so no tiling exists. The colour count is the invariant.

**Check.** Adjacent corners (different colours) would leave $31$ and $31$, and such a board is in fact tileable, which shows the invariant is sharp.

### Common mistake

Choosing a quantity that the moves do change. An invariant must be preserved by every legal move, which is exactly what makes it useful.
