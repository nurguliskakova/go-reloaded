Contributing to Go-Reloaded
Thank you for considering contributing to go-reloaded! This document outlines the guidelines for contributing to the project and clarifies its scope and limitations. By contributing, you agree to abide by these guidelines.
Project Scope
go-reloaded is a text processing tool written in Go, designed to perform specific transformations on an input text file, including:

Converting hexadecimal ((hex)) and binary ((bin)) numbers to decimal.
Modifying word case with (up), (low), (cap), optionally for multiple words (e.g., (up, 2)).
Adjusting punctuation spacing (e.g., word , → word,).
Handling quotation marks (e.g., ' word ' → 'word').
Converting "a" to "an" before vowels or 'h'.

The project is developed as part of an educational exercise and adheres to the requirements specified by Tomorrow School. It uses only standard Go packages and is intended to be lightweight and portable.
Limitations
The following limitations apply to the project, and contributions should respect these boundaries:

Input Assumptions: The program assumes well-formed text input. It may not handle malformed input (e.g., invalid hexadecimal/binary numbers, unbalanced quotation marks) robustly.
Edge Cases: Certain edge cases (e.g., punctuation at the start of a file, empty files, or extremely large inputs) may not be fully optimized or tested.
Performance: The tool is designed for small to medium-sized text files. Performance for very large files is not guaranteed.
Features: Only the transformations specified in the project requirements are supported. Additional features (e.g., new markers, regex-based processing) are out of scope unless explicitly approved.
Dependencies: Only standard Go packages are allowed. External libraries are not supported.
Testing: While unit tests are recommended, the project may not include exhaustive test coverage for all edge cases.

If issues arise during project evaluation, these limitations can be referenced to clarify the intended scope and functionality.
How to Contribute

Fork the Repository:

Fork the repository at https://01.tomorrow-school.ai/git/niskakova/go-reloaded.
Clone your fork to your local machine:git clone https://01.tomorrow-school.ai/git/<your-username>/go-reloaded




Create a Branch:

Create a new branch for your changes:git checkout -b feature/your-feature-name




Make Changes:

Ensure your code follows Go best practices (e.g., clear variable names, proper error handling).
Add or update unit tests in files with the _test.go suffix to cover your changes.
Do not introduce external dependencies.
Keep changes within the project scope (see above).


Test Your Changes:

Run existing tests:go test


Add new tests if necessary to verify your changes.
Verify that your changes work with the provided example inputs (see README.md).


Commit Your Changes:

Write clear, concise commit messages:git commit -m "Add support for handling edge case in punctuation processing"




Push and Create a Pull Request:

Push your branch to your fork:git push origin feature/your-feature-name


Create a pull request against the main repository’s main branch.
In the pull request description, explain:
What the change does.
Why it is necessary.
Any limitations or assumptions in your change.




Code Review:

The project maintainer (or auditors) will review your pull request.
Be prepared to address feedback or make additional changes.



Code Style

Follow Go’s standard formatting (use gofmt or go fmt).
Use meaningful variable and function names.
Include comments for complex logic.
Handle errors appropriately using Go’s error handling conventions.
Keep functions focused and modular.

Reporting Issues
If you encounter bugs or have suggestions:

Open an issue in the repository.
Provide a clear description, including:
Steps to reproduce the issue.
Expected vs. actual behavior.
Sample input/output, if applicable.



Disclaimer
This project is provided "as is" for educational purposes. The maintainer is not responsible for any damages or issues arising from the use of this software. Contributions are welcome but must align with the project’s scope and limitations. If disputes arise during project evaluation, the limitations outlined above can be referenced to clarify the project’s intended functionality.
License
This project is licensed under the MIT License. See the LICENSE file for details.
