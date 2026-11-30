# Pipeline

```mermaid
flowchart LR
    subgraph read["Read Parquet"]
        direction LR
        A["Create<br/>*.parquet"] --> B["MatchFiles"]
        B --> C["ReadMatches"]
        C --> D["Decode<br/>Translation"]
    end

    subgraph write["Transform and write"]
        direction LR
        E["ParDo<br/>toRecord"] --> F["AddFixedKey"]
        F --> G["GroupByKey"]
        G --> H["Write CSV"]
        H --> I[("output.csv")]
    end

    D --> E
```