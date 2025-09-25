#!/bin/bash
ls -1U --time=atime --sort=time --indicator-style=slash --ignore=".*" | paste -sd,
