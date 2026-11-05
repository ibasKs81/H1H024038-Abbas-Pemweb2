@props(['sks'])

@php
    // SKS 3 ke atas berwarna hijau (bg-success), di bawah 3 berwarna kuning/orange (bg-warning)
    $badgeColor = $sks >= 3 ? 'bg-success' : 'bg-warning text-dark';
@endphp

<span class="badge {{ $badgeColor }}">
    {{ $sks }} SKS
</span>