# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Instructions

* Write Unit testable code. Favor patterns like dependency injection so unit testing is easy
* Write unit tests! Unit tests should have high coverage and should cover a wide range of possible inputs
* Write in-code documentation for methods and packages, so someone looking at it in generated docs can tell what things are supposed to do.
* Favor the stdlib when possible. If you need additional functionality, only use popular, well-documented third party libraries.
* Make sure unit tests pass! If they don't check if the unit test is failing because it's out of date, incorrectly made, or if the code is wrong.
* Make examples in an `examples/` directory, so that people can figure out how to use the program with examples.
* Make documentation. Assume you'll be deployed in a place that supports a wiki, so create a `wiki/` folder with documentation on using the library.
* Run tools for formatting code, when it makes sense. Code should lint and match formatting standards.
