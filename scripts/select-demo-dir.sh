#!/usr/bin/env bash
set -euo pipefail

default_dir="${1:-test/terraform/aws-vpc-basic}"
prompt_enabled="${2:-false}"
root_dir="${3:-test/terraform}"

if [[ "${prompt_enabled}" != "true" || ! -t 0 ]]; then
  printf '%s\n' "${default_dir}"
  exit 0
fi

if [[ ! -d "${root_dir}" ]]; then
  printf '%s\n' "${default_dir}"
  exit 0
fi

dirs=()
while IFS= read -r dir; do
  dirs+=("${dir}")
done < <(find "${root_dir}" -mindepth 1 -maxdepth 1 -type d | sort)
if [[ ${#dirs[@]} -eq 0 ]]; then
  printf '%s\n' "${default_dir}"
  exit 0
fi

default_index=1
for i in "${!dirs[@]}"; do
  if [[ "${dirs[$i]}" == "${default_dir}" ]]; then
    default_index=$((i + 1))
    break
  fi
done

printf 'Select Terraform test dir for dashboard:\n' >&2
for i in "${!dirs[@]}"; do
  number=$((i + 1))
  marker=' '
  if [[ ${number} -eq ${default_index} ]]; then
    marker='*'
  fi
  printf '  %s %d) %s\n' "${marker}" "${number}" "${dirs[$i]}" >&2
done
printf 'Choose [1-%d] (default %d): ' "${#dirs[@]}" "${default_index}" >&2

read -r answer
if [[ -z "${answer}" ]]; then
  printf '%s\n' "${dirs[$((default_index - 1))]}"
  exit 0
fi

if [[ ! "${answer}" =~ ^[0-9]+$ ]] || (( answer < 1 || answer > ${#dirs[@]} )); then
  printf 'Invalid selection: %s\n' "${answer}" >&2
  exit 2
fi

printf '%s\n' "${dirs[$((answer - 1))]}"
