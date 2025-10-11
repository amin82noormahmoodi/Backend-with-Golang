/*
Overview of Computer Memory and Its Use in Programming

1. Main Hardware Components:
   - CPU: performs numerical calculations
   - RAM (Memory): stores data during program execution
   - GPU: handles graphics and image processing

2. RAM (Random Access Memory):
   - Fast, volatile memory; contents are lost when power is off
   - Random Access: can access any memory location directly
   - Unlike slower or sequential storage like HDD/SSD

3. Programming Perspective:
   - Memory is seen as a large linear array
   - Each memory cell is a byte (8 bits) → byte-addressable
   - High-level languages allow arrays of different types, each occupying multiple bytes

4. Memory Segments:
   - Stack:
     - Stores local variables of functions
     - LIFO behavior like a stack data structure
     - Limited size (e.g., ~8MB)
     - Stack Overflow occurs if exceeded
   - Heap:
     - Dynamic memory allocation at runtime
     - Requires allocation (malloc/new) and deallocation (free)
     - Risks: out-of-bounds access, double free, memory leaks
     - Modern languages (Java, Go) use Garbage Collector to reduce manual freeing
   - Code Segment:
     - Stores compiled program code (Read-Only)
   - Data Segment:
     - Stores global variables
     - Values usually initialized at runtime

5. Addressing:
   - Each memory cell has a unique address
   - Typically shown in hexadecimal (e.g., 0xABC14FE)
   - Pointers store and use these addresses

6. Pointers:
   - Data type for storing memory addresses
   - Key for accessing and managing heap memory
   - Allow reading/writing data via stored addresses

Conclusion:
- Memory can be viewed as a large linear array in programming
- Proper stack and heap management prevents errors
- OS enforces security and organization via virtual memory and segments
- Modern languages provide tools to reduce memory mistakes
*/