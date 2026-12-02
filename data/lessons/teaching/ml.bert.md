# BERT and Pretraining

**BERT:** A bidirectional transformer encoder pretrained with masked language modeling (MLM) plus next-sentence prediction (NSP), then fine-tuned per task. Base has 12 layers, large has 24; RoBERTa later dropped NSP.

## Worked: masking one batch

Take 100 tokens with the standard 15 percent mask rate:
1. Choose $0.15\cdot 100 = 15$ tokens to mask.
2. Of the 15, roughly 12 become [MASK], 2 become random tokens, 1 stays unchanged, the mix stops the model gaming the mask token.
3. The loss predicts only those 15 originals: bidirectional context (both sides) informs every prediction.

So MLM turns raw text into supervision: hide tokens, predict them from full surroundings, no labels needed.

## Worked: pretrain then fine-tune

Take BERT base pretrained on Wikipedia and BookCorpus:
1. Pretraining learns general language: syntax, facts, word relations, expensive, done once.
2. Fine-tuning on SQuAD swaps in one question-answering head and trains all weights a few more epochs, cheap, per task.
3. The same base adapts to classification, NER, or entailment by changing only the head and the data.

So pretraining amortizes language knowledge across tasks: one big unsupervised run, many small supervised adaptations.

## When NSP goes away

Ablations showed NSP barely helped: RoBERTa removed it, trained longer on more data with dynamic masking, and scored higher. Pretrain with MLM at scale; treat auxiliary objectives as guilty until proven useful.

## Theorem (masked language modelling trains a bidirectional encoder)

BERT corrupts a fraction of the input tokens, typically $15\%$, and trains the model to recover them from both sides; the objective is
$$\sum_{i\in\text{mask}}-\log P(x_i\mid x_{\setminus\text{mask}}),$$
which forces every layer to use context from both directions.

## Proof

Predicting a masked token from both sides means the representation of position $i$ cannot simply copy the token, since it is absent; the model must aggregate the surrounding tokens, which is what makes the encoder bidirectional. A left-to-right objective would allow each position to see its own past, so a stack of layers could learn a trivial copy and the representations would be less informative.

## Worked example

**Step 1.** Sequence of 128 tokens, 15 masked, vocabulary 30,000.
**Step 2.** The loss is an average of 15 cross entropies over 30,000 classes.
**Step 3.** An untrained model gives $\log30000=10.31$ per token; a trained one reaches about $2$.

**Answer.** loss falls from $10.31$ to about $2$ per masked token.

**Check.** The loss is bounded below by the entropy of the true conditional distribution, so a value near $2$ means the model assigns about $e^{-2}=0.135$ probability to the correct token among 30,000.

### Common mistake

fine-tuning with a large learning rate; the pretrained representations are destroyed and the advantage over training from scratch disappears.
