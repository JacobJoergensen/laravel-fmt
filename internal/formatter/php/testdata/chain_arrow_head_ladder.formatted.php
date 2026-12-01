<?php

test('shows the record', function () {
    $this->get('/records/41')->assertView(fn (Snapshot $view) => $view
        ->component('Records/Show')
        ->has('record', fn (Snapshot $view) => $view
            ->where('id', $record->id)
            ->where('subject', 'A subject')
            ->has('owner', fn (Snapshot $view) => $view
                ->where('id', 1)
                ->where('name', 'Someone')
            )
        )
    );

    $this->get('/x')->assertView(fn ($view) => $view
        ->has('items', 2)->where('items.0.id', $first->id)
    );

    $this->get(route('records.show', $owner))->assertView(fn ($view) => $view
        ->where('owner.records_count', 2)
        ->where('pinnedRecord', null)
        ->has('records.data', 1)
        ->where('records.data.0.id', $other->id)
    );

    $this->get('/x')->assertView(fn ($view) => $view
        ->items()[0]->name()
    );

    $this->get('/x')->assertView(fn ($view) => $view
        ->has('items', 2)
        ->where('items.0.id', $first->id)
    );
});

$other = fn () => $this
    ->with('a')
    ->label('xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx');
