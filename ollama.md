# Ollama Models

Be sure to correctly configure context size in Ollama directly, not just in the plugin settings. At 4k they were all pretty worthless; the notes below are after increasing to 16k. 

## Candidates
### qwen3-coder:30b (Q4_K_M / ~19GB):

It is a 30B parameter Mixture-of-Experts (MoE) model with around 3.3B active parameters per token. Because it only activates a fraction of its weights at a time, it delivers top-tier coding performance while fitting comfortably across your 12GB VRAM and system RAM. It supports a large 256K context window.
```
ollama run qwen3-coder:30b
```

### devstral:24b (~14GB):

A strong, specialized coding and agentic model scoring high on benchmarks (like SWE-Bench Verified) that easily fits into your hardware envelope with room to spare for context.
```
ollama run devstral:24b
```

**This model is referential only, it can't make changes.**

### qwen3.6:27b (Q4 / ~17GB):

A newer coding-tuned release in the Qwen family designed as an agentic-coding upgrade with a 256K context window.
``` 
ollama run qwen3.6:27b 
```

## Evaluations
### &#10007; devstral:24b
Fast for brainstorming and exploration, but can't read or write files.

### &check; qwen3-coder:30b
When asked about authentication, correctly mapped our implementation but did nto go further - no suggestions, nothing extra. Present the technical implementation.

When prompted to add rate limiting it decided on IP based rate limiting, and added user lockout for failed login attempts. The implementation was more elaborate, and nearly worked on the first pass - there were CORS errors due to a redundant subrouter definition, and it was unable to find the bug. 

### &check; qwen3.6:27b
Slower than wqen3-coder, less technical responses, more creative. 

When asked about authentication, it correctly mapped our implementation and also commented that our user Roles are unused and we should think about adding rate limiting. 

When prompted to add rate limiting it decided to add a token bucket implementation for global rate limiting. Simpler changes, but worked on first pass. 


