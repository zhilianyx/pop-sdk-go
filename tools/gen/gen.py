#!/usr/bin/env python3
"""Generate Go API request/response structs from PDD POP Java SDK source."""

import os
import re
import sys
from pathlib import Path

JAVA_SDK_ROOT = Path("/home/gavin/gavin5210/sdk/pop-sdk-extracted/jar/com/pdd/pop/sdk/http/api")
GO_SDK_ROOT = Path("/home/gavin/gavin5210/pop-sdk-go/api")

SCALAR_TYPE_MAP = {
    "Integer": "*int",
    "Long": "*int64",
    "Boolean": "*bool",
    "String": "*string",
    "Double": "*float64",
    "Float": "*float64",
    "Object": "any",
    "Void": "any",
    "FileItem": "*pop.FileItem",
}

LIST_SCALAR_MAP = {
    "Integer": "*int",
    "Long": "*int64",
    "Boolean": "*bool",
    "String": "*string",
    "Double": "*float64",
    "Float": "*float64",
    "Object": "any",
}

def java_type_to_go(java_type: str) -> tuple[str, bool]:
    """Convert Java type to Go type. Returns (go_type, is_file_item)."""
    java_type = java_type.strip()
    if java_type.startswith("List<"):
        inner = java_type[5:-1].strip()
        go_inner = LIST_SCALAR_MAP.get(inner, inner)
        return f"[]{go_inner}", False
    is_file = java_type == "FileItem"
    return SCALAR_TYPE_MAP.get(java_type, f"*{java_type}"), is_file

def to_pascal(name: str) -> str:
    """camelCase or snake_case to PascalCase."""
    if "_" in name:
        return "".join(w.capitalize() for w in name.split("_") if w)
    if name:
        return name[0].upper() + name[1:]
    return name

def platform_from_path(path: Path) -> int:
    parts = str(path)
    if "/ark/" in parts:
        return 1
    if "/file/" in parts:
        return 2
    return 0

def extract_fields(text: str) -> list[tuple[str, str, str]]:
    """
    Extract (json_key, java_type, go_name) for @JsonProperty annotated fields.
    Handles multi-line patterns. Deduplicates by go_name (first wins).
    """
    fields = []
    seen_go_names = set()
    pattern = re.compile(
        r'@JsonProperty\("([^"]+)"\)\s+private\s+([\w<>\[\]]+)\s+(\w+)\s*;',
        re.MULTILINE
    )
    for m in pattern.finditer(text):
        json_key = m.group(1)
        java_type = m.group(2)
        go_name = to_pascal(m.group(3))
        if go_name not in seen_go_names:
            seen_go_names.add(go_name)
            fields.append((json_key, java_type, go_name))
    return fields

def extract_static_classes(text: str) -> list[tuple[str, list]]:
    """
    Extract (class_name, fields) for each nested static inner class.
    Uses brace counting to find class body.
    """
    classes = []
    class_re = re.compile(r'public\s+static\s+class\s+(\w+)\s*\{')
    field_re = re.compile(
        r'@JsonProperty\("([^"]+)"\)\s+private\s+([\w<>\[\]]+)\s+(\w+)\s*;',
        re.MULTILINE
    )
    for m in class_re.finditer(text):
        class_name = m.group(1)
        start = m.end()
        depth = 1
        i = start
        while i < len(text) and depth > 0:
            if text[i] == '{':
                depth += 1
            elif text[i] == '}':
                depth -= 1
            i += 1
        body = text[start:i-1]
        fields = []
        seen_go_names = set()
        for fm in field_re.finditer(body):
            json_key = fm.group(1)
            java_type = fm.group(2)
            go_name = to_pascal(fm.group(3))
            if go_name not in seen_go_names:
                seen_go_names.add(go_name)
                fields.append((json_key, java_type, go_name))
        classes.append((class_name, fields))
    return classes

def prefix_type(go_type: str, prefix: str, known_types: set) -> str:
    """
    Prefix bare type references (non-scalar) with the given prefix,
    only if the type name is in known_types.
    """
    if go_type.startswith("[]"):
        inner = go_type[2:]
        prefixed_inner = prefix_type(inner, prefix, known_types)
        return f"[]{prefixed_inner}"
    if go_type.startswith("*"):
        inner = go_type[1:]
        if inner in known_types:
            return f"*{prefix}{inner}"
        return go_type
    # bare type (e.g. in list element context)
    if go_type in known_types:
        return f"{prefix}{go_type}"
    return go_type

def gen_request_file(class_name: str, api_type: str, platform: int,
                     is_get: bool, fields: list, has_file_item: bool,
                     inner_classes: list) -> str:
    # Build a set of all inner class names so we can prefix references
    inner_class_names = {ic[0] for ic in inner_classes}

    lines = [
        "package request",
        "",
        'import "github.com/gavin5210/pop-sdk-go/pop"',
        "",
        f"type {class_name} struct {{",
        "\tpop.BaseRequest",
    ]
    file_item_field = None
    seen_go_names = set()
    for json_key, java_type, go_name in fields:
        if go_name in seen_go_names:
            continue
        seen_go_names.add(go_name)
        go_type, is_file = java_type_to_go(java_type)
        if is_file:
            file_item_field = go_name
        # Prefix inner class type references with class_name
        go_type = prefix_type(go_type, class_name, inner_class_names)
        lines.append(f'\t{go_name} {go_type} `json:"{json_key},omitempty"`')
    lines.append("}")
    lines.append("")
    lines.append(f'func (r *{class_name}) GetType() string {{ return "{api_type}" }}')
    lines.append("")
    if is_get:
        lines.append(f"func (r *{class_name}) GetHttpMethod() pop.HttpMethod {{ return pop.GET }}")
        lines.append("")
    if platform != 0:
        lines.append(f"func (r *{class_name}) GetPlatform() int {{ return {platform} }}")
        lines.append("")
    if file_item_field:
        lines.append(f"func (r *{class_name}) GetFileItem() *pop.FileItem {{ return r.{file_item_field} }}")
        lines.append("")
    lines.append(f"func (r *{class_name}) GetUserParams() map[string]string {{")
    lines.append("\tm := map[string]string{}")
    seen_go_names2 = set()
    for json_key, java_type, go_name in fields:
        if go_name in seen_go_names2:
            continue
        seen_go_names2.add(go_name)
        go_type, is_file = java_type_to_go(java_type)
        if not is_file:
            lines.append(f'\tpop.SetParam(m, "{json_key}", r.{go_name})')
    lines.append("\treturn m")
    lines.append("}")
    lines.append("")

    # Emit inner class types, prefixed with class_name
    for ic_name, ic_fields in inner_classes:
        lines.append(f"type {class_name}{ic_name} struct {{")
        seen_ic_names = set()
        for json_key, java_type, go_name in ic_fields:
            if go_name in seen_ic_names:
                continue
            seen_ic_names.add(go_name)
            go_type, _ = java_type_to_go(java_type)
            go_type = prefix_type(go_type, class_name, inner_class_names)
            lines.append(f'\t{go_name} {go_type} `json:"{json_key},omitempty"`')
        lines.append("}")
        lines.append("")

    return "\n".join(lines)

def gen_response_file(class_name: str, main_fields: list, inner_classes: list) -> str:
    # Build a set of all inner class names
    inner_class_names = {ic[0] for ic in inner_classes}

    lines = [
        "package response",
        "",
        'import "github.com/gavin5210/pop-sdk-go/pop"',
        "",
        f"type {class_name} struct {{",
        "\tpop.PopBaseResponse",
    ]
    for json_key, java_type, go_name in main_fields:
        go_type, _ = java_type_to_go(java_type)
        # Prefix inner class type references with class_name
        go_type = prefix_type(go_type, class_name, inner_class_names)
        lines.append(f'\t{go_name} {go_type} `json:"{json_key},omitempty"`')
    lines.append("}")
    lines.append("")
    for inner_name, inner_fields in inner_classes:
        lines.append(f"type {class_name}{inner_name} struct {{")
        for json_key, java_type, go_name in inner_fields:
            go_type, _ = java_type_to_go(java_type)
            go_type = prefix_type(go_type, class_name, inner_class_names)
            lines.append(f'\t{go_name} {go_type} `json:"{json_key},omitempty"`')
        lines.append("}")
        lines.append("")
    return "\n".join(lines)

def process_file(java_file: Path) -> tuple[str, str, str] | None:
    """Returns (kind, platform_dir, class_name, go_content) or None on failure."""
    text = java_file.read_text(encoding="utf-8", errors="replace")

    # Extract class name
    class_m = re.search(r'public\s+class\s+(\w+)\s+extends', text)
    if not class_m:
        return None
    class_name = class_m.group(1)

    # Determine kind
    if "Request" in class_name:
        kind = "request"
    elif "Response" in class_name:
        kind = "response"
    else:
        return None

    # Platform from path
    platform = platform_from_path(java_file)
    path_str = str(java_file)
    if "/ark/" in path_str:
        platform_dir = "ark"
    elif "/file/" in path_str:
        platform_dir = "file"
    else:
        platform_dir = "pop"

    if kind == "request":
        api_type_m = re.search(r'getType\(\)[^{]*\{[^}]*return\s+"([^"]+)"', text, re.DOTALL)
        api_type = api_type_m.group(1) if api_type_m else ""
        is_get = bool(re.search(r'return\s+HttpMethod\.GET', text))
        # Extract only the main class body fields (before first static inner class)
        main_body_end = text.find("public static class")
        if main_body_end == -1:
            main_body = text
        else:
            main_body = text[:main_body_end]
        fields = extract_fields(main_body)
        has_file = any(f[1] == "FileItem" for f in fields)
        inner_classes = extract_static_classes(text)
        content = gen_request_file(class_name, api_type, platform, is_get, fields, has_file, inner_classes)
    else:
        # Only extract fields from the main class body (before first static inner class)
        main_body_end = text.find("public static class")
        if main_body_end == -1:
            main_body = text
        else:
            main_body = text[:main_body_end]
        main_fields = extract_fields(main_body)
        inner_classes = extract_static_classes(text)
        content = gen_response_file(class_name, main_fields, inner_classes)

    return kind, platform_dir, class_name, content

def main():
    count = 0
    errors = 0
    for java_file in sorted(JAVA_SDK_ROOT.rglob("*.java")):
        result = process_file(java_file)
        if result is None:
            errors += 1
            continue
        kind, platform_dir, class_name, content = result
        out_dir = GO_SDK_ROOT / platform_dir / kind
        out_dir.mkdir(parents=True, exist_ok=True)
        out_file = out_dir / f"{class_name}.go"
        out_file.write_text(content, encoding="utf-8")
        count += 1

    print(f"Generated {count} Go files under {GO_SDK_ROOT}")
    if errors:
        print(f"  {errors} files skipped (no class/extends pattern)")

if __name__ == "__main__":
    main()
