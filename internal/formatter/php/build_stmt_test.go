package php

import "testing"

func TestBuildKeepsAnEmptyStatementBodyOnTheHeader(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"while", "<?php while ($a);", "while ($a);\n"},
		{"for", "<?php for (;$i<3;$i++);", "for (; $i < 3; $i++);\n"},
		{"foreach", "<?php foreach ($a as $b);", "foreach ($a as $b);\n"},
		{"if", "<?php if ($a);", "if ($a);\n"},
		{"if chain", "<?php if ($a); elseif ($b); else;", "if ($a);\nelseif ($b);\nelse;\n"},
		{"else after a block", "<?php if ($a) {} else;", "if ($a) {\n} else;\n"},
		{"do while", "<?php do; while ($a);", "do;\nwhile ($a);\n"},
		{"trailing comment", "<?php while ($a) ; // t", "while ($a); // t\n"},
		{"comment before the semicolon", "<?php while ($a) /* c */ ;", "while ($a) /* c */ ;\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildPHP(t, tc.src)
			if want := "<?php\n\n" + tc.want; got != want {
				t.Fatalf("got %q, want %q", got, want)
			}

			if again := buildPHP(t, got); again != got {
				t.Fatalf("not idempotent: %q then %q", got, again)
			}
		})
	}
}

func TestBuildWritesElseIfAsOneElseif(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"chain",
			"<?php if ($a) { a(); } else if ($b) { b(); } else if ($c) { c(); } else { d(); }",
			"if ($a) {\n    a();\n} elseif ($b) {\n    b();\n} elseif ($c) {\n    c();\n} else {\n    d();\n}\n",
		},
		{"braceless", "<?php if ($a) a(); else if ($b) b();", "if ($a) {\n    a();\n} elseif ($b) {\n    b();\n}\n"},
		{"if inside an else block", "<?php if ($a) {} else { if ($b) {} }", "if ($a) {\n} else {\n    if ($b) {\n    }\n}\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildPHP(t, tc.src)
			if want := "<?php\n\n" + tc.want; got != want {
				t.Fatalf("got %q, want %q", got, want)
			}

			if again := buildPHP(t, got); again != got {
				t.Fatalf("not idempotent: %q then %q", got, again)
			}
		})
	}
}

func TestBuildKeepsTheAuthorsBlankLineBetweenSwitchCases(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"blank kept",
			"<?php switch ($a) {\n    case 1:\n        return 1;\n\n    case 2:\n        return 2;\n}",
			"switch ($a) {\n    case 1:\n        return 1;\n\n    case 2:\n        return 2;\n}\n",
		},
		{
			"no blank stays packed",
			"<?php switch ($a) {\n    case 1:\n        return 1;\n    default:\n        return 2;\n}",
			"switch ($a) {\n    case 1:\n        return 1;\n    default:\n        return 2;\n}\n",
		},
		{
			"blank lines collapse to one",
			"<?php switch ($a) {\n    case 1:\n        return 1;\n\n\n\n    default:\n        return 2;\n}",
			"switch ($a) {\n    case 1:\n        return 1;\n\n    default:\n        return 2;\n}\n",
		},
		{
			"blank before the first case dropped",
			"<?php switch ($a) {\n\n    case 1:\n        return 1;\n}",
			"switch ($a) {\n    case 1:\n        return 1;\n}\n",
		},
		{
			"blank before and after a comment kept",
			"<?php switch ($a) {\n    case 1:\n        return 1;\n\n    // fallback\n\n    default:\n        return 2;\n}",
			"switch ($a) {\n    case 1:\n        return 1;\n\n    // fallback\n\n    default:\n        return 2;\n}\n",
		},
		{
			"comment hugging its case stays hugged",
			"<?php switch ($a) {\n    case 1:\n        return 1;\n\n    // fallback\n    default:\n        return 2;\n}",
			"switch ($a) {\n    case 1:\n        return 1;\n\n    // fallback\n    default:\n        return 2;\n}\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildPHP(t, tc.src)
			if want := "<?php\n\n" + tc.want; got != want {
				t.Fatalf("got %q, want %q", got, want)
			}

			if again := buildPHP(t, got); again != got {
				t.Fatalf("not idempotent: %q then %q", got, again)
			}
		})
	}
}
