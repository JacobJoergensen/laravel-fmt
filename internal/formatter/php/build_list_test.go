package php

import (
	"bytes"
	"strings"
	"testing"

	"github.com/JacobJoergensen/laravel-fmt/internal/config"
)

func TestArrowChainPastASubscriptUnhugsLikeAnyChain(t *testing.T) {
	src := []byte("<?php\n\n$this->get('/x')->assertView(fn ($p) => $p->" + strings.Repeat("m", 85) + "()[0]->has('b', 1));\n")
	want := "<?php\n\n$this->get('/x')->assertView(\n    fn ($p) => $p->" + strings.Repeat("m", 85) + "()[0]\n" +
		"        ->has('b', 1),\n);\n"

	got := mustFormat(t, src, config.Default())

	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}

	if twice := mustFormat(t, got, config.Default()); !bytes.Equal(twice, got) {
		t.Fatalf("not idempotent.\n=== once ===\n%s\n=== twice ===\n%s", got, twice)
	}
}

func TestValueStaysOnItsArrowLineWhenPintJoinsIt(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"array value",
			"$a = ['google' => filled(config('services.google.picker.api_key')) && filled(config('services.google.client_id_value_string'))];",
			"$a = [\n    'google' => filled(config('services.google.picker.api_key'))\n" +
				"        && filled(config('services.google.client_id_value_string')),\n];",
		},
		{
			"match result",
			"$a = match ($p) {\n    self::GoogleDrive => filled(config('services.google.picker.api_key')) && filled(config('services.google.client_id')),\n};",
			"$a = match ($p) {\n    self::GoogleDrive => filled(config('services.google.picker.api_key'))\n" +
				"        && filled(config('services.google.client_id')),\n};",
		},
	}

	cfg := config.Default()
	cfg.PHP.ArrowValueOnKeyLine = true

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := string(mustFormat(t, []byte("<?php\n\n"+tc.src+"\n"), cfg))

			if want := "<?php\n\n" + tc.want + "\n"; got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}

			if twice := string(mustFormat(t, []byte(got), cfg)); twice != got {
				t.Fatalf("not idempotent.\n=== once ===\n%s\n=== twice ===\n%s", got, twice)
			}
		})
	}
}

func TestACommentEndingTheOpeningBracketsLineStaysThere(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"a line comment": {
			"foo([ // [tl! highlight:2]\n    A::class,\n]);",
			"foo([ // [tl! highlight:2]\n    A::class,\n]);",
		},
		"an empty array": {
			"$a = [ // [tl! highlight]\n];",
			"$a = [ // [tl! highlight]\n];",
		},
		"a comment before the first element": {
			"$a = [/* c */ 1];",
			"$a = [\n    /* c */\n    1,\n];",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := mustFormat(t, []byte("<?php\n\n"+tc.src+"\n"), config.Default())

			if want := "<?php\n\n" + tc.want + "\n"; string(got) != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}

			if twice := mustFormat(t, got, config.Default()); !bytes.Equal(twice, got) {
				t.Fatalf("not idempotent:\n%s", twice)
			}
		})
	}
}

func TestArrayKeyStaysOnOneLinePastThePrintWidth(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"beside a value that cannot break": {
			"$a = [\n    realpath(__DIR__.'/../../Routing/Console/stubs/controller.nested.singleton.api.stub')" +
				" => 'controller.nested.singleton.api.stub',\n];",
			"$a = [\n    realpath(__DIR__.'/../../Routing/Console/stubs/controller.nested.singleton.api.stub')" +
				" => 'controller.nested.singleton.api.stub',\n];",
		},
		"beside a value that breaks in place": {
			"$a = [\n    'truncate '.$this->wrapTable($query->from).' restart identity'" +
				".(static::$cascadeTruncate ? ' cascade' : '') => ['a' => 1, 'b' => 2],\n];",
			"$a = [\n    'truncate '.$this->wrapTable($query->from).' restart identity'" +
				".(static::$cascadeTruncate ? ' cascade' : '') => [\n        'a' => 1,\n        'b' => 2,\n    ],\n];",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := mustFormat(t, []byte("<?php\n\n"+tc.src+"\n"), config.Default())

			if want := "<?php\n\n" + tc.want + "\n"; string(got) != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}

			if twice := mustFormat(t, got, config.Default()); !bytes.Equal(twice, got) {
				t.Fatalf("not idempotent:\n%s", twice)
			}
		})
	}
}

func TestBrokenTrailingArgumentKeepsItsIndentAfterAHuggedArray(t *testing.T) {
	cases := []struct {
		name   string
		callee string
	}{
		{"this chain", "$this->repository->get"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := "<?php\n\nfunction g()\n{\n" +
				"    f([\n        'a' => 1,\n    ], " + tc.callee + "([\n        'x',\n    ]));\n}\n"
			want := "<?php\n\nfunction g()\n{\n" +
				"    f(\n        [\n            'a' => 1,\n        ],\n" +
				"        " + tc.callee + "([\n            'x',\n        ]),\n    );\n}\n"

			got := string(mustFormat(t, []byte(src), config.Default()))
			if got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}

			if twice := string(mustFormat(t, []byte(got), config.Default())); twice != got {
				t.Fatalf("not idempotent.\n=== once ===\n%s\n=== twice ===\n%s", got, twice)
			}
		})
	}
}

// Pint's psr12 keeps the arguments on the call's line and hugs the closure.
func TestEmptyClosureOnTwoLinesHugsAsAnArgument(t *testing.T) {
	cfg := config.Default()
	cfg.PHP.InlineEmptyClosureBodies = false

	src := "<?php\n\n$app->bind(Foo::class, function () {});\n"
	want := "<?php\n\n$app->bind(Foo::class, function () {\n});\n"

	got := mustFormat(t, []byte(src), cfg)
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}

	if again := mustFormat(t, got, cfg); !bytes.Equal(again, got) {
		t.Fatalf("not idempotent:\n%s\nthen:\n%s", got, again)
	}
}

func TestCommentOnlyClosureHugsAsAnArgument(t *testing.T) {
	src := "<?php\n\n$items->each(function ($value, $key) {\n    // Silence is golden!\n});\n"

	got := mustFormat(t, []byte(src), config.Default())
	if string(got) != src {
		t.Fatalf("got:\n%s\nwant:\n%s", got, src)
	}
}

func TestCommentOnlyArrayHugsAsAnArgument(t *testing.T) {
	tests := []string{
		"<?php\n\nreturn Response::json([\n    // ...\n]);\n",
		"<?php\n\n$batch = Bus::batch([\n    // ...\n])\n    ->then(function (Batch $batch) {\n        // ...\n    })\n    ->dispatch();\n",
	}

	for _, src := range tests {
		got := mustFormat(t, []byte(src), config.Default())
		if string(got) != src {
			t.Fatalf("got:\n%s\nwant:\n%s", got, src)
		}
	}
}

func TestAnonymousClassWithABodyHugsAsTheLastArgument(t *testing.T) {
	sameLine := config.Default()
	sameLine.PHP.AnonClassBraceStyle = config.BraceStyleSameLine

	cases := []struct {
		name string
		src  string
		want string
		cfg  *config.File
	}{
		{
			"sole argument before a chain",
			"Page::visit(new class extends Widget\n{\n    public $a = null;\n})\n    ->click('@x');",
			"Page::visit(new class extends Widget\n{\n    public $a = null;\n})->click('@x');",
			config.Default(),
		},
		{
			"last after another argument",
			"$this->app->instance(Foo::class, new class implements Foo\n{\n    public function run() {}\n});",
			"$this->app->instance(Foo::class, new class implements Foo\n{\n    public function run() {}\n});",
			config.Default(),
		},
		{
			"comment-only body",
			"$y = foo(new class($a, $b) extends Base\n{\n    // only a comment\n});",
			"$y = foo(new class($a, $b) extends Base\n{\n    // only a comment\n});",
			config.Default(),
		},
		{
			"brace on the same line",
			"Page::visit(new class extends Widget\n{\n    public $a = null;\n});",
			"Page::visit(new class extends Widget {\n    public $a = null;\n});",
			sameLine,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := mustFormat(t, []byte("<?php\n\n"+tc.src+"\n"), tc.cfg)

			if want := "<?php\n\n" + tc.want + "\n"; string(got) != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}

			if again := mustFormat(t, got, tc.cfg); !bytes.Equal(again, got) {
				t.Fatalf("not idempotent:\n%s\nthen:\n%s", got, again)
			}
		})
	}
}

func TestArrowBodyPassingAHeredocHugsWhateverItsLines(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			"long body line",
			"return $this->tap(fn (Page $page) => $page->script(<<<JS\n" +
				"    document.querySelectorAll(\"div[name=\\\"select.options.name\\\"] [select-option]\")[index].click();\nJS));",
		},
		{
			"nowdoc between chain links",
			"$page\n    ->see('Flat')\n    ->tap(fn (Page $page) => $page->script(<<<'JS'\n" +
				"    document.querySelectorAll(\"div[name=\\\"select.options.name\\\"]\");\nJS))\n    ->waitTo(fn () => true);",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := "<?php\n\n" + tc.src + "\n"

			got := mustFormat(t, []byte(src), config.Default())
			if string(got) != src {
				t.Fatalf("got:\n%s\nwant:\n%s", got, src)
			}
		})
	}
}

// The kept break would make the hug a width-forced one does; un-hugged, the
// arrow added a level without saving a line.
func TestArrowWithAuthorBrokenBodyCallHugs(t *testing.T) {
	tests := []string{
		"<?php\n\n$users->each(fn ($user) => $user->notify(\n    new InvoicePaid($invoice),\n));\n",
		"<?php\n\nHead::defaults(fn (HeadBuilder $head) => $head->twitter(\n    card: TwitterCard::SummaryWithLargeImage,\n));\n",
		"<?php\n\nAttribute::get(fn (): string => new Name(\n    $this->name,\n));\n",
	}

	for _, src := range tests {
		got := mustFormat(t, []byte(src), config.Default())
		if string(got) != src {
			t.Fatalf("got:\n%s\nwant:\n%s", got, src)
		}
	}
}

func TestCommentsBeforeAListCloserKeepTheItemsIndent(t *testing.T) {
	tests := []string{
		"<?php\n\nfoo(\n    $a, // y\n    // z\n);\n",
		"<?php\n\nfunction f(\n    $a, // y\n    /* z */\n) {}\n",
	}

	for _, want := range tests {
		got := mustFormat(t, []byte(want), config.Default())
		if string(got) != want {
			t.Fatalf("got\n%s\nwant\n%s", got, want)
		}
	}
}

func TestAlwaysBreakingChainArgumentHugsOnlyAsAFirstOrLastArgument(t *testing.T) {
	long := "$" + strings.Repeat("a", 80)

	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"hugged while the line fits",
			"$owner->assign($owner->items()->create([\n    'key' => $value,\n]));\n",
			"$owner->assign($owner->items()->create([\n    'key' => $value,\n]));\n",
		},
		{
			"one per line when every argument is named",
			"$owner->assign(user: $user, team: $owner->items()->create([\n    'key' => $value,\n]));\n",
			"$owner->assign(\n    user: $user,\n    team: $owner->items()->create([\n        'key' => $value,\n    ]),\n);\n",
		},
		{
			"one per line with two such arguments",
			"pair($a->x()->y([\n    'k' => 1,\n]), $b->x()->y([\n    'k' => 2,\n]));\n",
			"pair(\n    $a->x()->y([\n        'k' => 1,\n    ]),\n    $b->x()->y([\n        'k' => 2,\n    ]),\n);\n",
		},
		{
			"one per line as a middle argument",
			"$owner->assign($first, $owner->items()->create([\n    'key' => $value,\n]), $last);\n",
			"$owner->assign(\n    $first,\n    $owner->items()->create([\n        'key' => $value,\n    ]),\n    $last,\n);\n",
		},
		{
			"hugged as a first argument",
			"$owner->assign($owner->items()->create([\n    'key' => $value,\n]), $last);\n",
			"$owner->assign($owner->items()->create([\n    'key' => $value,\n]), $last);\n",
		},
		{
			"one per line once the hugged line overflows",
			"$owner->assign(" + long + ", $owner->items()->create([\n    'key' => $value,\n]));\n",
			"$owner->assign(\n    " + long + ",\n    $owner->items()->create([\n        'key' => $value,\n    ]),\n);\n",
		},
		{
			"hugged with a block comment before the closer",
			"$owner->assign($owner->items()->create([\n    'key' => $value,\n]) /* note */);\n",
			"$owner->assign($owner->items()->create([\n    'key' => $value,\n]) /* note */);\n",
		},
		{
			"one per line under a line comment before the closer",
			"$owner->assign($owner->items()->create([\n    'key' => $value,\n]) // note\n);\n",
			"$owner->assign(\n    $owner->items()->create([\n        'key' => $value,\n    ]), // note\n);\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := mustFormat(t, []byte("<?php\n\n"+tc.src), config.Default())
			if want := "<?php\n\n" + tc.want; string(got) != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}

			if twice := mustFormat(t, got, config.Default()); !bytes.Equal(twice, got) {
				t.Fatalf("not idempotent.\n=== once ===\n%s\n=== twice ===\n%s", got, twice)
			}
		})
	}
}

func TestArrayHugOnALinkCountsItsOpener(t *testing.T) {
	ladder := "$x\n    ->one()\n    ->two()\n    ->three()\n    ->each("
	fits := "$" + strings.Repeat("c", 105)
	over := "$" + strings.Repeat("c", 106)
	namedFits := "$" + strings.Repeat("c", 98)
	namedOver := "$" + strings.Repeat("c", 99)

	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"hugged at the print width",
			ladder + fits + ", ['k' => 1, 'l' => 2]);\n",
			ladder + fits + ", [\n        'k' => 1,\n        'l' => 2,\n    ]);\n",
		},
		{
			"one per line one column past it",
			ladder + over + ", ['k' => 1, 'l' => 2]);\n",
			ladder + "\n        " + over + ",\n        ['k' => 1, 'l' => 2],\n    );\n",
		},
		{
			"named array hugged at the print width",
			ladder + namedFits + ", items: ['k' => 1, 'l' => 2]);\n",
			ladder + namedFits + ", items: [\n        'k' => 1,\n        'l' => 2,\n    ]);\n",
		},
		{
			"named array one per line one column past it",
			ladder + namedOver + ", items: ['k' => 1, 'l' => 2]);\n",
			ladder + "\n        " + namedOver + ",\n        items: ['k' => 1, 'l' => 2],\n    );\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := mustFormat(t, []byte("<?php\n\n"+tc.src), config.Default())
			if want := "<?php\n\n" + tc.want; string(got) != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}

			if twice := mustFormat(t, got, config.Default()); !bytes.Equal(twice, got) {
				t.Fatalf("not idempotent.\n=== once ===\n%s\n=== twice ===\n%s", got, twice)
			}
		})
	}
}

func TestArrowValueLeavesItsKeyLineOnlyWhenItsOpenerOverflows(t *testing.T) {
	fits := strings.Repeat("c", 91)
	over := strings.Repeat("c", 92)

	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"body call splits on the key line while its opener fits",
			"$a = ['key' => fn ($i) => $i->" + fits + "($i), 'b' => 2];\n",
			"$a = [\n    'key' => fn ($i) => $i->" + fits + "(\n        $i,\n    ),\n    'b' => 2,\n];\n",
		},
		{
			"arrow moves below once the opener overflows",
			"$a = ['key' => fn ($i) => $i->" + over + "($i), 'b' => 2];\n",
			"$a = [\n    'key' =>\n        fn ($i) => $i->" + over + "($i),\n    'b' => 2,\n];\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := mustFormat(t, []byte("<?php\n\n"+tc.src), config.Default())
			if want := "<?php\n\n" + tc.want; string(got) != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}

			if twice := mustFormat(t, got, config.Default()); !bytes.Equal(twice, got) {
				t.Fatalf("not idempotent.\n=== once ===\n%s\n=== twice ===\n%s", got, twice)
			}
		})
	}
}

func TestFirstArgumentHugSkipsATrailingArgumentHoldingALineComment(t *testing.T) {
	src := "<?php\n\nfoo('one\ntwo', bar((# note\n$a)));\n"
	want := "<?php\n\nfoo(\n    'one\ntwo',\n    bar(\n        (# note\n        $a),\n    ),\n);\n"

	got := mustFormat(t, []byte(src), config.Default())
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}

	if twice := mustFormat(t, got, config.Default()); !bytes.Equal(twice, got) {
		t.Fatalf("not idempotent.\n=== once ===\n%s\n=== twice ===\n%s", got, twice)
	}
}

func TestKeyedBinaryValueWithABrokenOperandStaysBesideItsKey(t *testing.T) {
	src := "$x = ['key' => foo(\n    $a,\n    $b,\n)->%s === $a];"
	want := "$x = [\n    'key' => foo(\n        $a,\n        $b,\n    )->%s === $a,\n];"

	assertLayoutAtLength(t, src, want, 87)
}

func TestAssignedArgumentHugsAsItsValueWould(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"array", "<?php\n\n$target->fill($rows = [\n    'title' => 'Test',\n]);\n"},
		{"closure", "<?php\n\n$items->map($mapper = function ($item, $key) {\n    return $item;\n});\n"},
		{"closure after an argument", "<?php\n\n$items->reduce($start, $reducer = function ($carry, $item) {\n    return $carry;\n});\n"},
		{"named", "<?php\n\nfoo(rows: $rows = [\n    'a' => 1,\n]);\n"},
		{"compound", "<?php\n\nfoo($rows ??= [\n    'a' => 1,\n]);\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := buildPHP(t, tc.src); got != tc.src {
				t.Fatalf("got %q, want %q", got, tc.src)
			}
		})
	}
}

func TestKeyedSoleRowKeepsTheAuthorsHug(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"authored hug kept",
			"<?php\n\n$response->assertJson(['data' => [\n    'a' => 1,\n    'b' => 2,\n]]);\n",
			"<?php\n\n$response->assertJson(['data' => [\n    'a' => 1,\n    'b' => 2,\n]]);\n",
		},
		{
			"nested authored hugs kept",
			"<?php\n\n$rows = ['outer' => ['inner' => [\n    'a' => 1,\n]]];\n",
			"<?php\n\n$rows = ['outer' => ['inner' => [\n    'a' => 1,\n]]];\n",
		},
		{
			"assigned value",
			"<?php\n\nconfig(['app.schemes.test' => $config = [\n    'driver' => 'custom',\n]]);\n",
			"<?php\n\nconfig(['app.schemes.test' => $config = [\n    'driver' => 'custom',\n]]);\n",
		},
		{
			"constant key",
			"<?php\n\n$rows = [Kind::FIRST => [\n    'a' => 1,\n]];\n",
			"<?php\n\n$rows = [Kind::FIRST => [\n    'a' => 1,\n]];\n",
		},
		{
			"key on its own line stays expanded",
			"<?php\n\nconfig([\n    'logging.channel' => [\n        'driver' => 'single',\n    ],\n]);\n",
			"<?php\n\nconfig([\n    'logging.channel' => [\n        'driver' => 'single',\n    ],\n]);\n",
		},
		{
			"computed key stays expanded",
			"<?php\n\n$rows = [strtolower($key) => [\n    'a' => 1,\n]];\n",
			"<?php\n\n$rows = [\n    strtolower($key) => [\n        'a' => 1,\n    ],\n];\n",
		},
		{
			"key too wide for an argument hug",
			"<?php\n\n$this->assertDatabaseHas($table, ['a_very_long_configuration_key_name_that_keeps_going_on_and_on_and_on_and_on_more_and_more' => [\n    'a' => 1,\n]]);\n",
			"<?php\n\n$this->assertDatabaseHas(\n    $table,\n    ['a_very_long_configuration_key_name_that_keeps_going_on_and_on_and_on_and_on_more_and_more' => [\n        'a' => 1,\n    ]],\n);\n",
		},
		{
			"key too wide for the line",
			"<?php\n\n$rows = ['a_very_long_configuration_key_name_that_keeps_going_on_and_on_and_on_and_on_and_on_and_on_and_more_more_more_more' => [\n    'a' => 1,\n]];\n",
			"<?php\n\n$rows = [\n    'a_very_long_configuration_key_name_that_keeps_going_on_and_on_and_on_and_on_and_on_and_on_and_more_more_more_more' =>\n        [\n            'a' => 1,\n        ],\n];\n",
		},
		{
			"one-line source takes the default layout",
			"<?php\n\nfoo(['data' => ['first' => 'value one', 'second' => 'value two', 'third' => 'value three', 'fourth' => 'value four', 'fifth' => 'value five']]);\n",
			"<?php\n\nfoo([\n    'data' => [\n        'first' => 'value one',\n        'second' => 'value two',\n        'third' => 'value three',\n        'fourth' => 'value four',\n        'fifth' => 'value five',\n    ],\n]);\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildPHP(t, tc.src)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			if again := buildPHP(t, got); again != got {
				t.Fatalf("not idempotent: %q then %q", got, again)
			}
		})
	}
}

func TestAssignedCallArgumentCountsItsTargetInTheHugBudget(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"head fits the budget",
			"<?php\n\nsprintf($first, $second, $resultValue = format_the_value_for_output($value, [\n    'a' => 1,\n]));\n",
			"<?php\n\nsprintf($first, $second, $resultValue = format_the_value_for_output($value, [\n    'a' => 1,\n]));\n",
		},
		{
			"target pushes the head past the budget",
			"<?php\n\nsprintf($first, $second, $resultValue = format_the_value_for_the_output_now($value, [\n    'a' => 1,\n]));\n",
			"<?php\n\nsprintf(\n    $first,\n    $second,\n    $resultValue = format_the_value_for_the_output_now($value, [\n        'a' => 1,\n    ]),\n);\n",
		},
		{
			"by-reference ampersand counts",
			"<?php\n\nsprintf($first, $second, $resultValue = &format_the_value_for_output($value, [\n    'a' => 1,\n]));\n",
			"<?php\n\nsprintf(\n    $first,\n    $second,\n    $resultValue = &format_the_value_for_output($value, [\n        'a' => 1,\n    ]),\n);\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildPHP(t, tc.src)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			if again := buildPHP(t, got); again != got {
				t.Fatalf("not idempotent: %q then %q", got, again)
			}
		})
	}
}
