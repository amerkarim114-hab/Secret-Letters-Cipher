#!/bin/bash
cd "$(dirname "$0")"
python3 vig.py > /tmp/c_py.txt; g++ -O2 vig.cpp -o /tmp/vg && /tmp/vg > /tmp/c_cpp.txt
go run vig.go > /tmp/c_go.txt; java Vig.java > /tmp/c_java.txt; node vig.js > /tmp/c_js.txt
cat /tmp/c_py.txt; r=0; for f in cpp go java js; do if cmp -s /tmp/c_py.txt /tmp/c_$f.txt; then echo "$f OK"; else echo "$f DIFFERENT"; r=1; fi; done; exit $r
