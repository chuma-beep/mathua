# Arrays, loops and loop invariants

Objective: state and check an invariant that explains why a loop computes what it claims, then use a variant to prove termination. An invariant is the bridge between an algorithm's code and its correctness proof, and it is the first place where this sequence asks for reasoning rather than arithmetic.

An array is a fixed-size block of indexed cells. An algorithm that scans an array makes a claim about the part it has processed and the part it has not. That claim, true before the loop starts and preserved by every iteration, is the loop invariant.

## The loop invariant

For insertion sort, after the first \(k\) iterations the prefix \(A[1..k+1]\) is sorted and contains exactly the original first \(k+1\) keys. Initialisation holds for \(k=0\), because a one-element prefix is sorted. Maintenance holds because the next key is inserted into its correct position in the sorted prefix. Termination gives a fully sorted array when \(k=n-1\). Each of the three obligations is separate, and a proof that checks only maintenance is incomplete.

A statement that merely describes the code, such as "the loop has run \(k\) times", is not an invariant. A useful invariant constrains the data in a way that implies the postcondition at exit.

## Tracing a pass

Trace an insertion or selection pass by writing the array after each outer iteration. The trace exposes whether the implementation shifts or swaps, whether it works from the left or the right and whether equal keys keep their original order. A trace is also a counterexample detector: one array on which the stated invariant fails is enough to disprove it, and that is a legitimate and often faster proof of incorrectness.

## Termination and variants

A variant is a quantity that is a non-negative integer, decreases on every iteration and reaches zero at exit. For a loop with bounds \(i < j\) that moves \(i\) up and \(j\) down, the gap \(j-i\) decreases by two, so the iteration count is \(\lceil (j-i)/2 \rceil\). Correctness needs the invariant; termination needs the variant. A loop can be correct in the sense that its invariant holds whenever it exits and still fail to terminate, which is why both objects are named.

The learner should be able to propose an invariant, test it on the initial state and one iteration and give a variant that bounds the number of iterations.
