//! Keeps `api.json`, the list of the crate's public API, equal to the sources.
//!
//! The docs site generates the Rust reference page from that file. After a
//! change to the public API, update it in `libs/rust` with:
//!
//! ```text
//! UPDATE_API_SNAPSHOT=1 cargo test --test api_snapshot
//! ```
//!
//! The API is what a user of the crate can name: what `src/lib.rs` makes public,
//! followed through `pub mod` and `pub use`, with the inherent `pub` methods of
//! those types. The generated `proto` module is left out except for what
//! `lib.rs` re-exports. An item of a shape this test cannot write down makes it
//! fail, so that nothing public is left out without notice.

use serde::Serialize;
use std::collections::BTreeMap;
use std::path::Path;
use syn::{
    Attribute, Expr, Fields, FnArg, GenericArgument, GenericParam, Generics, ImplItem, Item, Lit,
    Meta, Pat, PathArguments, PointerMutability, ReceiverKind, ReturnType, Safety, Signature, Type,
    TypeParamBound, UseTree, Visibility, WherePredicate,
};

const UPDATE_COMMAND: &str = "UPDATE_API_SNAPSHOT=1 cargo test --test api_snapshot";

#[derive(Serialize)]
struct Snapshot {
    library: &'static str,
    package: &'static str,
    symbols: Vec<Symbol>,
}

#[derive(Debug, PartialEq, Serialize)]
struct Symbol {
    name: String,
    /// `type`, `func` or `method`.
    kind: &'static str,
    /// The type a method belongs to, or empty.
    parent: String,
    signature: String,
    /// The first sentence of the doc comment.
    doc: String,
}

/// The public symbols of the crate whose root file is `lib_rs`, sorted by
/// parent, then name, in byte order.
fn symbols(lib_rs: &Path) -> Vec<Symbol> {
    let mut krate = Modules::new();
    let dir = lib_rs.parent().expect("lib.rs is in a folder");
    let items = parse(lib_rs);
    load(&mut krate, Vec::new(), items, dir, dir);

    let mut exports = Vec::new();
    public_items(&krate, &[], &mut exports);
    let mut found = Vec::new();
    for export in &exports {
        found.push(describe(&krate, export));
    }
    methods(&krate, &exports, &mut found);
    found.sort_by(|a, b| (&a.parent, &a.name).cmp(&(&b.parent, &b.name)));
    found
}

/// The items of every module, by module path. The root's path is empty.
type Modules = BTreeMap<Vec<String>, Vec<Item>>;

fn parse(file: &Path) -> Vec<Item> {
    let source =
        std::fs::read_to_string(file).unwrap_or_else(|error| panic!("{}: {error}", file.display()));
    syn::parse_file(&source)
        .unwrap_or_else(|error| panic!("{}: {error}", file.display()))
        .items
}

/// Adds the module at `path` and the modules below it. `file_dir` is the folder
/// of the file the items are in, and `child_dir` the one that holds the files of
/// their child modules. Test modules are left out.
fn load(
    krate: &mut Modules,
    path: Vec<String>,
    items: Vec<Item>,
    file_dir: &Path,
    child_dir: &Path,
) {
    let mut own = Vec::new();
    for item in items {
        match item {
            Item::Mod(module) if is_test_only(&module.attrs) => {}
            Item::Mod(module) => {
                let name = module.ident.to_string();
                let child = [path.clone(), vec![name.clone()]].concat();
                let dir = child_dir.join(&name);
                if let Some((_, items)) = module.content.clone() {
                    load(krate, child, items, file_dir, &dir);
                } else if dir.join("mod.rs").exists() {
                    load(krate, child, parse(&dir.join("mod.rs")), &dir, &dir);
                } else {
                    let file = child_dir.join(format!("{name}.rs"));
                    load(krate, child, parse(&file), child_dir, &dir);
                }
                own.push(Item::Mod(module));
            }
            Item::Macro(include) if include.mac.path.is_ident("include") => {
                let name: syn::LitStr = include.mac.parse_body().expect("include! of a literal");
                let file = file_dir.join(name.value());
                load(krate, path.clone(), parse(&file), file_dir, child_dir);
                own.extend(krate.remove(&path).unwrap_or_default());
            }
            other => own.push(other),
        }
    }
    krate.insert(path, own);
}

fn is_test_only(attrs: &[Attribute]) -> bool {
    attrs.iter().any(|attr| {
        attr.path().is_ident("cfg")
            && attr
                .parse_args::<syn::Ident>()
                .is_ok_and(|ident| ident == "test")
    })
}

/// A type or function a user of the crate can name.
#[derive(Debug)]
struct Export {
    /// The module that defines it.
    module: Vec<String>,
    /// Its name there.
    ident: String,
    /// The name it is made public under.
    name: String,
}

/// Collects what the module at `path` makes public.
fn public_items(krate: &Modules, path: &[String], exports: &mut Vec<Export>) {
    for item in &krate[path] {
        match item {
            Item::Use(import) if is_public(&import.vis) => {
                for (segments, name) in imports(&import.tree, Vec::new()) {
                    exports.push(resolve(krate, path, &segments, name));
                }
            }
            Item::Mod(module) if is_public(&module.vis) => {
                // The generated code: only what lib.rs re-exports from it counts.
                if !(path.is_empty() && module.ident == "proto") {
                    let child = [path, &[module.ident.to_string()]].concat();
                    public_items(krate, &child, exports);
                }
            }
            Item::Use(_) | Item::Mod(_) | Item::Impl(_) => {}
            other => match named(other) {
                Some((ident, vis)) if is_public(vis) => exports.push(Export {
                    module: path.to_vec(),
                    ident: ident.to_string(),
                    name: ident.to_string(),
                }),
                Some(_) => {}
                None => assert!(
                    is_private(other),
                    "api_snapshot does not list this item in {path:?}"
                ),
            },
        }
    }
}

/// Whether an item of a kind the snapshot cannot write down is private, and so
/// can be passed over.
fn is_private(item: &Item) -> bool {
    let vis = match item {
        Item::Const(item) => &item.vis,
        Item::Static(item) => &item.vis,
        Item::Trait(item) => &item.vis,
        Item::Union(item) => &item.vis,
        _ => return false,
    };
    !is_public(vis)
}

fn is_public(vis: &Visibility) -> bool {
    matches!(vis, Visibility::Public(_))
}

/// The name and visibility of the kinds of item the snapshot can write down.
fn named(item: &Item) -> Option<(&syn::Ident, &Visibility)> {
    match item {
        Item::Struct(item) => Some((&item.ident, &item.vis)),
        Item::Enum(item) => Some((&item.ident, &item.vis)),
        Item::Type(item) => Some((&item.ident, &item.vis)),
        Item::Fn(item) => Some((&item.sig.ident, &item.vis)),
        _ => None,
    }
}

/// The paths a `use` tree names, each with the name it gives.
fn imports(tree: &UseTree, prefix: Vec<String>) -> Vec<(Vec<String>, String)> {
    let join = |name: String| [prefix.clone(), vec![name]].concat();
    match tree {
        UseTree::Path(path) => imports(&path.tree, join(path.ident.to_string())),
        UseTree::Name(leaf) => vec![(join(leaf.ident.to_string()), leaf.ident.to_string())],
        UseTree::Rename(leaf) => vec![(join(leaf.ident.to_string()), leaf.rename.to_string())],
        UseTree::Group(group) => group
            .items
            .iter()
            .flat_map(|tree| imports(tree, prefix.clone()))
            .collect(),
        _ => panic!("api_snapshot does not list what a glob re-export names"),
    }
}

/// Follows a re-export written in the module `from` to the item it names.
fn resolve(krate: &Modules, from: &[String], segments: &[String], name: String) -> Export {
    let (last, modules) = segments.split_last().expect("a use names something");
    let mut module = from.to_vec();
    for (i, segment) in modules.iter().enumerate() {
        match segment.as_str() {
            "crate" if i == 0 => module.clear(),
            "self" if i == 0 => {}
            "super" => {
                module.pop();
            }
            child => module.push(child.to_string()),
        }
    }
    let items = krate.get(&module).unwrap_or_else(|| {
        panic!("api_snapshot does not list re-exports from outside the crate: {segments:?}")
    });
    for item in items {
        if named(item).is_some_and(|(ident, _)| ident == last) {
            return Export {
                module,
                ident: last.clone(),
                name,
            };
        }
        // A private `use` is not part of the path, and may hold a glob.
        if let Item::Use(import) = item {
            if !is_public(&import.vis) {
                continue;
            }
            for (next, alias) in imports(&import.tree, Vec::new()) {
                if alias == *last {
                    return resolve(krate, &module, &next, name);
                }
            }
        }
    }
    panic!("api_snapshot does not list this re-export: {segments:?}")
}

/// The symbol of an exported type or function.
fn describe(krate: &Modules, export: &Export) -> Symbol {
    let item = krate[&export.module]
        .iter()
        .find(|item| named(item).is_some_and(|(ident, _)| *ident == export.ident))
        .expect("an export names an item");
    let name = &export.name;
    let (kind, attrs, signature) = match item {
        Item::Struct(item) => {
            let (generics, preds) = (params(&item.generics), where_clause(&item.generics));
            let head = format!("pub struct {name}{generics}");
            let signature = match &item.fields {
                Fields::Named(fields) => {
                    let public = fields.named.iter().filter(|field| is_public(&field.vis));
                    let mut shown: Vec<String> = public
                        .map(|field| {
                            let ident = field.ident.as_ref().expect("a named field");
                            format!("pub {ident}: {}", ty(&field.ty))
                        })
                        .collect();
                    if shown.is_empty() {
                        head + &preds
                    } else {
                        if shown.len() < fields.named.len() {
                            shown.push("..".into());
                        }
                        format!("{head}{preds} {{ {} }}", shown.join(", "))
                    }
                }
                Fields::Unnamed(fields) => {
                    let shown = list(fields.unnamed.iter().map(|field| {
                        if is_public(&field.vis) {
                            format!("pub {}", ty(&field.ty))
                        } else {
                            "_".into()
                        }
                    }));
                    format!("{head}({shown}){preds}")
                }
                Fields::Unit => head + &preds,
            };
            ("type", &item.attrs, signature)
        }
        Item::Enum(item) => {
            let (generics, preds) = (params(&item.generics), where_clause(&item.generics));
            let variants = list(item.variants.iter().map(variant));
            let signature = format!("pub enum {name}{generics}{preds} {{ {variants} }}");
            ("type", &item.attrs, signature)
        }
        Item::Type(item) => {
            let (generics, preds) = (params(&item.generics), where_clause(&item.generics));
            let target = ty(&item.ty);
            let signature = format!("pub type {name}{generics}{preds} = {target}");
            ("type", &item.attrs, signature)
        }
        Item::Fn(item) => ("func", &item.attrs, function(name, &item.sig)),
        _ => unreachable!("named() admits no other item"),
    };
    Symbol {
        name: name.clone(),
        kind,
        parent: String::new(),
        signature,
        doc: doc(attrs),
    }
}

fn variant(variant: &syn::Variant) -> String {
    let name = &variant.ident;
    match &variant.fields {
        Fields::Unit => name.to_string(),
        Fields::Unnamed(fields) => {
            format!("{name}({})", list(fields.unnamed.iter().map(|f| ty(&f.ty))))
        }
        Fields::Named(fields) => {
            let fields = list(fields.named.iter().map(|field| {
                let ident = field.ident.as_ref().expect("a named field");
                format!("{ident}: {}", ty(&field.ty))
            }));
            format!("{name} {{ {fields} }}")
        }
    }
}

/// Adds the public methods of the inherent `impl` blocks of the exported types.
fn methods(krate: &Modules, exports: &[Export], found: &mut Vec<Symbol>) {
    for (module, items) in krate {
        for item in items {
            let Item::Impl(block) = item else { continue };
            if block.trait_.is_some() {
                continue;
            }
            let Type::Path(of) = &*block.self_ty else {
                panic!("api_snapshot does not list an impl of this type in {module:?}")
            };
            let ident = &of.path.segments.last().expect("a type name").ident;
            let same_name: Vec<&Export> = exports.iter().filter(|e| *ident == e.ident).collect();
            let Some(export) = same_name.iter().find(|e| e.module == *module) else {
                assert!(
                    same_name.is_empty(),
                    "api_snapshot does not list an impl of {ident} outside its module: {module:?}"
                );
                continue;
            };
            for member in &block.items {
                let method = match member {
                    ImplItem::Fn(method) => method,
                    ImplItem::Const(item) if !is_public(&item.vis) => continue,
                    _ => panic!("api_snapshot does not list this member of {ident}"),
                };
                if is_public(&method.vis) {
                    let name = method.sig.ident.to_string();
                    found.push(Symbol {
                        signature: function(&name, &method.sig),
                        name,
                        kind: "method",
                        parent: export.name.clone(),
                        doc: doc(&method.attrs),
                    });
                }
            }
        }
    }
}

/// The first sentence of a doc comment's first paragraph.
fn doc(attrs: &[Attribute]) -> String {
    let lines = attrs.iter().filter_map(|attr| match &attr.meta {
        Meta::NameValue(meta) if meta.path.is_ident("doc") => match &meta.value {
            Expr::Lit(value) => match &value.lit {
                Lit::Str(text) => Some(text.value()),
                _ => None,
            },
            _ => None,
        },
        _ => None,
    });
    let text = lines.collect::<Vec<_>>().join("\n");
    let paragraph = text
        .lines()
        .map(str::trim)
        .skip_while(|line| line.is_empty())
        .take_while(|line| !line.is_empty() && !line.starts_with('#') && !line.starts_with("```"))
        .collect::<Vec<_>>()
        .join(" ");
    let end = paragraph.match_indices(". ").find(|(at, _)| {
        let before = &paragraph[..*at];
        !before.ends_with("e.g") && !before.ends_with("i.e")
    });
    match end {
        Some((at, _)) => paragraph[..=at].to_string(),
        None => paragraph,
    }
}

// The rest writes parts of the syntax tree back out on one line. `syn` cannot
// print without a further crate, so each shape is spelled out here.

fn list(parts: impl Iterator<Item = String>) -> String {
    parts.collect::<Vec<_>>().join(", ")
}

/// A function's signature. A `mut` on a binding taken by value is not part of
/// the API and is left out.
fn function(name: &str, sig: &Signature) -> String {
    assert!(
        sig.abi.is_none() && sig.variadic.is_none() && !matches!(sig.safety, Safety::Safe(_)),
        "api_snapshot does not list foreign functions: {name}"
    );
    let mut out = String::from("pub ");
    if sig.constness.is_some() {
        out.push_str("const ");
    }
    if sig.asyncness.is_some() {
        out.push_str("async ");
    }
    if matches!(sig.safety, Safety::Unsafe(_)) {
        out.push_str("unsafe ");
    }
    let inputs = list(sig.inputs.iter().map(argument));
    let (generics, preds) = (params(&sig.generics), where_clause(&sig.generics));
    let output = returns(&sig.output);
    out + &format!("fn {name}{generics}({inputs}){output}{preds}")
}

fn argument(input: &FnArg) -> String {
    match input {
        FnArg::Receiver(receiver) => match &receiver.kind {
            ReceiverKind::Value => "self".into(),
            ReceiverKind::Reference(_, lifetime, mutability) => {
                let lifetime = lifetime
                    .as_ref()
                    .map(|l| format!("{l} "))
                    .unwrap_or_default();
                let mutability = if mutability.is_some() { "mut " } else { "" };
                format!("&{lifetime}{mutability}self")
            }
            ReceiverKind::Typed(_, of) => format!("self: {}", ty(of)),
            _ => panic!("api_snapshot does not list this receiver"),
        },
        FnArg::Typed(input) => {
            let binding = match &*input.pat {
                Pat::Ident(pat) => pat.ident.to_string(),
                Pat::Wild(_) => "_".into(),
                _ => panic!("api_snapshot does not list an argument pattern"),
            };
            format!("{binding}: {}", ty(&input.ty))
        }
    }
}

fn returns(output: &ReturnType) -> String {
    match output {
        ReturnType::Default => String::new(),
        ReturnType::Type(_, of) => format!(" -> {}", ty(of)),
    }
}

fn params(generics: &Generics) -> String {
    let params = list(generics.params.iter().map(|param| match param {
        GenericParam::Lifetime(param) => {
            let bounds = param.bounds.iter().map(ToString::to_string);
            with_bounds(param.lifetime.to_string(), bounds.collect())
        }
        GenericParam::Type(param) => {
            let bounds = param.bounds.iter().map(bound).collect();
            let default = param.default.as_ref();
            let default = default.map(|(_, of)| format!(" = {}", ty(of)));
            with_bounds(param.ident.to_string(), bounds) + &default.unwrap_or_default()
        }
        GenericParam::Const(param) => format!("const {}: {}", param.ident, ty(&param.ty)),
    }));
    if params.is_empty() {
        params
    } else {
        format!("<{params}>")
    }
}

fn where_clause(generics: &Generics) -> String {
    let Some(clause) = &generics.where_clause else {
        return String::new();
    };
    let predicates = list(clause.predicates.iter().map(|predicate| match predicate {
        WherePredicate::Lifetime(p) => {
            let bounds = p.bounds.iter().map(ToString::to_string);
            with_bounds(p.lifetime.to_string(), bounds.collect())
        }
        WherePredicate::Type(p) => {
            let bounds = p.bounds.iter().map(bound).collect();
            let subject = higher_ranked(p.lifetimes.as_ref()) + &ty(&p.bounded_ty);
            with_bounds(subject, bounds)
        }
        _ => panic!("api_snapshot does not list this where clause"),
    }));
    format!(" where {predicates}")
}

fn with_bounds(subject: String, bounds: Vec<String>) -> String {
    if bounds.is_empty() {
        subject
    } else {
        format!("{subject}: {}", bounds.join(" + "))
    }
}

fn higher_ranked(lifetimes: Option<&syn::BoundLifetimes>) -> String {
    let Some(bound) = lifetimes else {
        return String::new();
    };
    let names = list(bound.lifetimes.iter().map(|param| match param {
        GenericParam::Lifetime(param) => param.lifetime.to_string(),
        _ => panic!("api_snapshot does not list this higher-ranked bound"),
    }));
    format!("for<{names}> ")
}

fn bounds<'a>(all: impl IntoIterator<Item = &'a TypeParamBound>) -> String {
    let all: Vec<String> = all.into_iter().map(bound).collect();
    all.join(" + ")
}

fn bound(bound: &TypeParamBound) -> String {
    match bound {
        TypeParamBound::Lifetime(lifetime) => lifetime.to_string(),
        TypeParamBound::Trait(of) => {
            let maybe = if of.maybe.is_some() { "?" } else { "" };
            let ranked = higher_ranked(of.lifetimes.as_ref());
            let out = format!("{ranked}{maybe}{}", path(&of.path));
            if of.paren_token.is_some() {
                format!("({out})")
            } else {
                out
            }
        }
        _ => panic!("api_snapshot does not list this bound"),
    }
}

fn ty(of: &Type) -> String {
    match of {
        Type::Path(of) => match &of.qself {
            None => path(&of.path),
            // `<T as a::Trait>::Item`: `position` segments of the path name the trait.
            Some(qself) => {
                let segments: Vec<String> = of.path.segments.iter().map(segment).collect();
                let (of_trait, rest) = segments.split_at(qself.position);
                let colons = if of.path.leading_colon.is_some() {
                    "::"
                } else {
                    ""
                };
                let of_trait = if of_trait.is_empty() {
                    String::new()
                } else {
                    format!(" as {colons}{}", of_trait.join("::"))
                };
                format!("<{}{of_trait}>::{}", ty(&qself.ty), rest.join("::"))
            }
        },
        Type::Reference(of) => {
            let lifetime = of.lifetime.as_ref().map(|l| format!("{l} "));
            let mutability = if of.mutability.is_some() { "mut " } else { "" };
            let lifetime = lifetime.unwrap_or_default();
            format!("&{lifetime}{mutability}{}", ty(&of.elem))
        }
        Type::Ptr(of) => match of.mutability {
            PointerMutability::Mut(_) => format!("*mut {}", ty(&of.elem)),
            _ => format!("*const {}", ty(&of.elem)),
        },
        Type::Tuple(of) if of.elems.len() == 1 => format!("({},)", ty(&of.elems[0])),
        Type::Tuple(of) => format!("({})", list(of.elems.iter().map(ty))),
        Type::Slice(of) => format!("[{}]", ty(&of.elem)),
        Type::Array(of) => format!("[{}; {}]", ty(&of.elem), expression(&of.len)),
        Type::ImplTrait(of) => format!("impl {}", bounds(&of.bounds)),
        Type::TraitObject(of) => format!("dyn {}", bounds(&of.bounds)),
        Type::Paren(of) => format!("({})", ty(&of.elem)),
        Type::Group(of) => ty(&of.elem),
        Type::Never(_) => "!".into(),
        Type::Infer(_) => "_".into(),
        _ => panic!("api_snapshot does not list this type"),
    }
}

fn path(of: &syn::Path) -> String {
    let segments: Vec<String> = of.segments.iter().map(segment).collect();
    let colons = if of.leading_colon.is_some() { "::" } else { "" };
    format!("{colons}{}", segments.join("::"))
}

fn segment(segment: &syn::PathSegment) -> String {
    let name = &segment.ident;
    match &segment.arguments {
        PathArguments::None => name.to_string(),
        PathArguments::AngleBracketed(of) => {
            format!("{name}<{}>", list(of.args.iter().map(generic_argument)))
        }
        PathArguments::Parenthesized(of) => {
            let inputs = list(of.inputs.iter().map(|input| ty(&input.ty)));
            format!("{name}({inputs}){}", returns(&of.output))
        }
    }
}

fn generic_argument(argument: &GenericArgument) -> String {
    match argument {
        GenericArgument::Lifetime(lifetime) => lifetime.to_string(),
        GenericArgument::Type(of) => ty(of),
        GenericArgument::Const(value) => expression(value),
        GenericArgument::AssocType(of) if of.generics.is_none() => {
            format!("{} = {}", of.ident, ty(&of.ty))
        }
        GenericArgument::Constraint(of) if of.generics.is_none() => {
            format!("{}: {}", of.ident, bounds(&of.bounds))
        }
        _ => panic!("api_snapshot does not list this generic argument"),
    }
}

fn expression(value: &Expr) -> String {
    match value {
        Expr::Lit(value) => match &value.lit {
            Lit::Int(number) => number.to_string(),
            _ => panic!("api_snapshot does not list this constant"),
        },
        Expr::Path(value) => path(&value.path),
        _ => panic!("api_snapshot does not list this constant"),
    }
}

fn render(symbols: Vec<Symbol>) -> String {
    let snapshot = Snapshot {
        library: "rust",
        package: env!("CARGO_PKG_NAME"),
        symbols,
    };
    serde_json::to_string_pretty(&snapshot).expect("symbols serialize") + "\n"
}

/// One line for each symbol of a snapshot, to name what differs.
fn lines(json: &str) -> Vec<String> {
    let value: serde_json::Value = serde_json::from_str(json).unwrap_or_default();
    let symbols = value["symbols"].as_array().cloned().unwrap_or_default();
    symbols.iter().map(|symbol| symbol.to_string()).collect()
}

#[test]
fn api_json_matches_the_public_api() {
    let root = Path::new(env!("CARGO_MANIFEST_DIR"));
    let file = root.join("api.json");
    let current = render(symbols(&root.join("src/lib.rs")));
    if std::env::var("UPDATE_API_SNAPSHOT").as_deref() == Ok("1") {
        std::fs::write(&file, current).expect("write api.json");
        return;
    }

    let committed = std::fs::read_to_string(&file).unwrap_or_default();
    let (old, new) = (lines(&committed), lines(&current));
    let only = |these: &[String], others: &[String]| {
        let missing = these.iter().filter(|line| !others.contains(line));
        missing
            .map(|line| format!("\n    {line}"))
            .collect::<String>()
    };
    assert!(
        committed == current,
        "api.json does not match the public API of the crate.\n  \
         Only in the sources:{}\n  Only in api.json:{}\n\
         Update the file in libs/rust with:\n  {UPDATE_COMMAND}\n",
        only(&new, &old),
        only(&old, &new),
    );
}

/// Writes a small crate to a folder and returns what `symbols` finds in it.
fn symbols_of(files: &[(&str, &str)]) -> Vec<Symbol> {
    let dir = tempfile::tempdir().expect("temporary folder");
    for (name, source) in files {
        std::fs::write(dir.path().join(name), source).expect("write fixture");
    }
    symbols(&dir.path().join("lib.rs"))
}

#[test]
fn lists_what_a_user_can_name_and_nothing_else() {
    let found = symbols_of(&[
        (
            "lib.rs",
            r#"
            pub mod proto { include!("proto.rs"); }
            pub mod gaiatest;
            mod client;
            const PRIVATE: usize = 1;
            pub use client::{Client, Error, Outcome};
            pub use proto::{inner::Stub, Message as Reply};
            "#,
        ),
        (
            "proto.rs",
            r#"
            pub struct Message {
                pub id: ::prost::alloc::string::String,
            }
            pub struct NotReexported;
            pub mod inner {
                use std::fmt::*;
                pub struct Stub<T> {
                    inner: T,
                }
                impl<T> Stub<T>
                where
                    T: Clone,
                {
                    pub fn call<F>(&mut self, with: F) -> Result<Vec<(T, u8)>, &'static str>
                    where
                        F: Fn(&T) -> bool + Send,
                        <T as IntoIterator>::Item: Into<Box<dyn Send>>,
                    {
                        todo!()
                    }
                }
            }
            "#,
        ),
        (
            "gaiatest.rs",
            r#"
            /// A test server.
            pub struct Server;
            impl Server {
                /// Starts it. A second sentence.
                pub async fn start(_options: Option<&str>) -> Result<Self, String> {
                    todo!()
                }
            }
            "#,
        ),
        (
            "client.rs",
            r#"
            /// A client for a daemon,
            /// e.g. a local one. Not listed.
            ///
            /// Not listed either.
            pub struct Client {
                secret: String,
            }
            impl Client {
                const RETRIES: u8 = 3;
                pub fn with(mut self, value: impl Into<String>) -> Self {
                    self
                }
                pub(crate) fn internal(&self) {}
                fn private(&self) {}
            }
            impl Drop for Client {
                fn drop(&mut self) {}
            }
            #[derive(Debug)]
            pub enum Error {
                Status(Box<Code>),
                Missing { id: String },
                Locked,
            }
            pub type Outcome<T> = std::result::Result<T, Error>;
            pub struct NotExported;
            impl NotExported {
                pub fn leak() {}
            }
            "#,
        ),
    ]);

    let found: Vec<[&str; 5]> = found
        .iter()
        .map(|s| [&s.parent[..], &s.name, s.kind, &s.signature, &s.doc])
        .collect();
    assert_eq!(
        found,
        vec![
            ["", "Client", "type", "pub struct Client", "A client for a daemon, e.g. a local one."],
            ["", "Error", "type", "pub enum Error { Status(Box<Code>), Missing { id: String }, Locked }", ""],
            ["", "Outcome", "type", "pub type Outcome<T> = std::result::Result<T, Error>", ""],
            ["", "Reply", "type", "pub struct Reply { pub id: ::prost::alloc::string::String }", ""],
            ["", "Server", "type", "pub struct Server", "A test server."],
            ["", "Stub", "type", "pub struct Stub<T>", ""],
            ["Client", "with", "method", "pub fn with(self, value: impl Into<String>) -> Self", ""],
            ["Server", "start", "method", "pub async fn start(_options: Option<&str>) -> Result<Self, String>", "Starts it."],
            ["Stub", "call", "method", "pub fn call<F>(&mut self, with: F) -> Result<Vec<(T, u8)>, &'static str> where F: Fn(&T) -> bool + Send, <T as IntoIterator>::Item: Into<Box<dyn Send>>", ""],
        ]
    );
}

#[test]
#[should_panic(expected = "does not list")]
fn refuses_a_public_item_it_cannot_write_down() {
    symbols_of(&[("lib.rs", "pub const LIMIT: usize = 1;")]);
}
