# throughput
**Dynamic Sharding Strategies for Distributed Transactional Systems**

### Paper Information
- **Author(s):** Arunkumar Sambandam
- **Published In:** *********************************************International Journal of Leading Research Publication (IJLRP)
- **Publication Date:** ******Aug 2021
- **ISSN:** E-ISSN: **********2582-8010
- **DOI:**
- **Impact Factor:** *******9.56

### Abstract
This paper addresses the problem of throughput degradation in distributed transactional systems caused by static sharding strategies. Conventional sharding scatters related data across multiple shards, forcing transactions to span nodes and increasing coordination, communication, and synchronization overhead. As concurrency grows, cross‑shard interactions become frequent, leading to longer execution paths, resource contention, and declining throughput. Adding more nodes does not yield proportional performance gains because communication overhead dominates execution time. These limitations highlight the need for adaptive sharding strategies that enhance data locality, minimize inter‑shard communication, and sustain high transaction rates in large‑scale environments.

## Key Contributions

- **Adaptive Shard Management:**
Proposed dynamic sharding strategies that reorganize partitions based on runtime locality, reducing cross‑shard transactions and improving throughput efficiency.

- **Transaction Locality Optimization:**
Designed mechanisms to cluster frequently accessed records together, minimizing distributed coordination and synchronization overhead during multi‑shard operations.

- **Throughput Scalability Analysis:**  
Analyzed how static sharding causes diminishing returns with cluster growth, showing communication overhead dominates execution time in large deployments.

- **Prototype Simulation and Validation:**  
Implemented simulation models to evaluate static sharding, validating throughput limitations and demonstrating improvements achievable through adaptive shard placement.

- **Framework for Efficient Coordination:**  
Established a methodology to minimize inter‑shard communication, reduce lock contention, and sustain higher transaction rates under intensive workloads.

## Relevance and Impact
- **Higher Transaction Capacity:** 
Dynamic sharding sustains more transactions per second by reducing coordination delays and improving effective utilization of resources.

- **Stable Performance at Scale:**  
Maintains consistent throughput as clusters expand, avoiding plateau effects observed in static sharding systems.

- **Reduced Overhead Costs:**  
Lower synchronization and communication requirements decrease bandwidth usage, infrastructure overhead, and operational expenses.

- **Improved Resource Utilization:**  
Aligning shard placement with access locality balances workloads, preventing bottlenecks and idle capacity across nodes.

- **Practical Deployment Value:**  
Provides a reference model for industry and research, offering adaptive shard management strategies suitable for production databases and academic exploration.

### Experimental Results (Summary)

  | Nodes | Static Placement Hops | Locality aware placement hops | Improvment (%)|
  |-------|-----------------------| ------------------------------| --------------|
  | 3     |  3.2                  | 1.7                           | 47            |
  | 5     |  4.0                  | 2.0                           | 50            |
  | 7     |  4.8                  | 2.3                           | 52            |
  | 9     |  5.6                  | 2.6                           | 54            |
  | 11    |  6.3                  | 2.9                           | 54            |

### Citation
Data Locality Optimization for Low Latency Distributed Systems
* Arunkumar Sambandam
* ***********************************International Journal of Leading Research Publication 
* ISSN E-ISSN: *****************************2582-8010
* License \
This research is shared for a academic and research purposes. For commercial use, please contact the author.\
**Resources** \
https://www.ijlrp.com*****************/ \
**Author Contact** \
**LinkedIn**: https://www.linkedin.com/**** | **Email**: arunkumar.sambandam@yahoo.com








