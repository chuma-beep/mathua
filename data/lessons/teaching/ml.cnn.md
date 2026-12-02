# Convolutional Neural Networks

**CNN:** Layers that slide small learnable filters over the input, reusing the same weights at every position to detect local patterns, followed by ReLU activations and pooling. Weight sharing makes them the default for image data.

## Worked: output size

Take a $5\times 5$ image, a $3\times 3$ filter, stride 1, no padding:
1. Slide the filter: it fits at rows 1–3, 2–4, 3–5, 3 positions vertically, 3 horizontally.
2. In general, $(5-3)/1 + 1 = 3$ positions per side, so the output is $3\times 3$.
3. Each output cell is one filter placement: 9 multiply-adds, 9 placements, 81 ops total.

So convolution arithmetic is placement counting: output size follows from input size, filter size, stride, and padding.

## Worked: why sharing saves parameters

Take the same $5\times 5$ input mapped to 9 outputs:
1. Fully connected needs $25\cdot 9 = 225$ weights plus 9 biases, every input-output pair is independent.
2. A $3\times 3$ convolutional filter needs 9 weights plus 1 bias, reused at all 9 positions.
3. Fewer parameters means less memorization and translation robustness: the same edge detector fires wherever the edge appears.

So sharing trades position-specific freedom for sample efficiency, the right trade wherever location should not matter.

## When convolutions are wrong

On data with no spatial locality (shuffled pixels, tabular features) the locality assumption buys nothing and the constraint only hurts. Convolve where neighbors correlate; use fully connected or attention layers where they do not.

## Theorem (convolution shares weights across positions)

A convolution layer applies the same kernel at every position, so a kernel of size $k\times k$ with $c$ input and $f$ output channels has $k^2cf+f$ parameters independent of the image size, and each output unit sees a $k\times k$ receptive field.

## Proof

Weight sharing is the definition: the same $k^2cf$ numbers are reused at every spatial offset, which is why the parameter count does not grow with the input. Translation equivariance follows because shifting the input shifts every output by the same amount, and stacking layers composes receptive fields additively, so a deep stack sees a large context with few parameters.

## Worked example

**Step 1.** Input $32\times32$, one channel; kernel $3\times3$, 8 filters, valid padding.
**Step 2.** Parameters $9\cdot1\cdot8+8=80$.
**Step 3.** Output size $30\times30\times8$; a dense layer to the same output would need $32\cdot32\cdot30\cdot30\cdot8$ weights.

**Answer.** 80 parameters against roughly $7.4\times10^6$ for a dense equivalent.

**Check.** The output is $30\times30$ because a $3\times3$ kernel with no padding removes one pixel from each side.

### Common mistake

flattening the image before the first convolutional layer; that discards the locality the weight sharing depends on.
