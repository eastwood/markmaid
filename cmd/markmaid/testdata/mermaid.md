# Mermaid Diagrams Test

## Simple Flowchart

```mermaid
flowchart TD
    A[Start] --> B{Decision?}
    B -->|Yes| C[Do this]
    B -->|No| D[Do that]
    C --> E[End]
    D --> E
```

## Simple Pie Chart

```mermaid
pie title Feature Distribution
    "Feature A" : 40
    "Feature B" : 30
    "Feature C" : 30
```
