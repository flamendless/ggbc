package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"

	"github.com/flamendless/ggbc/internal/enums"
	"golang.org/x/term"
)

func promptString(label string) string {
	fmt.Fprint(os.Stderr, label)
	reader := bufio.NewReader(os.Stdin)
	s, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	return strings.TrimSpace(s)
}

func promptPassword(label string) string {
	fmt.Fprint(os.Stderr, label)
	if term.IsTerminal(int(syscall.Stdin)) {
		b, err := term.ReadPassword(int(syscall.Stdin))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			log.Fatal(err)
		}
		return string(b)
	}
	return promptString("")
}

func promptPasswordWithConfirm() string {
	for {
		password := promptPassword("Password: ")
		confirm := promptPassword("Confirm password: ")
		if password == confirm {
			return password
		}
		fmt.Fprintln(os.Stderr, "passwords do not match, try again")
	}
}

func promptUserType() string {
	options := enums.AllUserTypes
	for {
		fmt.Fprintln(os.Stderr, "User type:")
		for i, ut := range options {
			fmt.Fprintf(os.Stderr, "  %d) %s\n", i+1, ut.String())
		}
		fmt.Fprint(os.Stderr, "Choice [1]: ")
		choice := promptString("")
		if choice == "" {
			return enums.USER_TYPE_SUPERUSER.String()
		}
		if i, ok := parseChoiceIndex(choice, len(options)); ok {
			return options[i].String()
		}
		if ut := enums.ParseUserTypeToEnum(choice); ut.IsValid() {
			return ut.String()
		}
		fmt.Fprintln(os.Stderr, "invalid user type, try again")
	}
}

func parseChoiceIndex(choice string, n int) (int, bool) {
	var i int
	if _, err := fmt.Sscanf(choice, "%d", &i); err != nil {
		return 0, false
	}
	i--
	if i < 0 || i >= n {
		return 0, false
	}
	return i, true
}
