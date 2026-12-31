# Prepare a devstack for the acceptance tests: create the resources the tests
# need, and export their IDs together with the credentials of the given user:
#
#   source scripts/stackenv.sh admin|demo
#
# The resources are created on the first call and their IDs written to
# ${DEVSTACK_PATH}/tpo-acceptance.env; later calls only switch the user.
# Delete that file to create them again, for example after a new stack.sh run.

DEVSTACK_PATH=${DEVSTACK_PATH:-/opt/stack/devstack}
TPO_ENV_FILE=${DEVSTACK_PATH}/tpo-acceptance.env

pushd "${DEVSTACK_PATH}" > /dev/null || return 1

if [[ ! -f ${TPO_ENV_FILE} ]]; then
  source openrc admin admin

  openstack flavor create m1.acctest --id 99 --ram 512 --disk 10 --vcpu 1 --ephemeral 10
  openstack flavor create m1.resize --id 98 --ram 512 --disk 11 --vcpu 1 --ephemeral 10

  # dump some additional info
  openstack extension list --network
  openstack network service provider list

  _NET_FLAVOR=$(openstack network flavor list | grep -i super-router | head -n 1)
  if [[ -z ${_NET_FLAVOR} ]]; then
    openstack network flavor profile create --description "User-defined router flavor profile" --enable --driver neutron.services.ovn_l3.service_providers.user_defined.UserDefined
    openstack network flavor create super-router --service-type L3_ROUTER_NAT --description "Super Router Flavor"
    openstack network flavor add profile super-router "$(openstack network flavor profile list --format value -c ID | head -n 1)"
  fi

  if [[ -n ${OS_LB_ENVIRONMENT} ]]; then
    _LB_FP_ID=$(openstack loadbalancer flavorprofile create --provider amphora --flavor-data '{"loadbalancer_topology": "SINGLE"}' --name lb.acctest -f value -c id)
    openstack loadbalancer flavor create --name lb.acctest --flavorprofile "${_LB_FP_ID}" --description "Octavia flavor for acceptance tests" --enable
  fi

  if [[ -n ${OS_DB_ENVIRONMENT} ]]; then
    # The Trove guest runs the database in a container, 512 MB isn't enough.
    openstack flavor create db.acctest --id 97 --ram 2048 --disk 20 --vcpu 1
    # Second flavor to resize the database instance flavor in place.
    openstack flavor create db.acctest.resize --id 96 --ram 2048 --disk 20 --vcpu 2
  fi

  _IMAGE=$(openstack image list | grep -i cirros | head -n 1)
  _MAGNUM_IMAGE_ID=$(openstack image list --format value -c Name -c ID | grep -i ubuntu | cut -d ' ' -f 1 | head -n 1)
  if [[ -z ${_MAGNUM_IMAGE_ID} ]]; then
    _MAGNUM_IMAGE_ID=$(openstack image list --format value -c Name -c ID | grep -i coreos | cut -d ' ' -f 1 | head -n 1)
  fi

  cat > "${TPO_ENV_FILE}" << ENV
export OS_IMAGE_ID="$(awk -F'|' '{print $2}' <<< "${_IMAGE}" | tr -d ' ')"
export OS_IMAGE_NAME="$(awk -F'|' '{print $3}' <<< "${_IMAGE}" | tr -d ' ')"
export OS_NETWORK_ID="$(openstack network show private -c id -f value)"
export OS_EXTGW_ID="$(openstack network show public -c id -f value)"
export OS_NETWORK_FLAVOR_ID="$(openstack network flavor show super-router -c id -f value)"
export OS_DRAGENT_ID="$(openstack bgp dragent list -c id -f value)"
export OS_DRAGENT_HOST="$(openstack bgp dragent list -c host -f value)"
export OS_HYPERVISOR_HOSTNAME="$(openstack hypervisor list -f value -c "Hypervisor Hostname" | head -n 1)"
export OS_COMPUTE_HOST="$(openstack compute service list --service nova-compute -f value -c Host | head -n 1)"
export OS_POOL_NAME=public
export OS_FLAVOR_ID=99
export OS_FLAVOR_NAME=m1.acctest
export OS_DOMAIN_ID=default
export OS_MAGNUM_IMAGE="${_MAGNUM_IMAGE_ID}"
export OS_MAGNUM_FLAVOR=99
ENV

  if [[ -n ${OS_LB_ENVIRONMENT} ]]; then
    echo "export OS_LB_FLAVOR_NAME=lb.acctest" >> "${TPO_ENV_FILE}"
  fi

  if [[ -n ${OS_DB_ENVIRONMENT} ]]; then
    cat >> "${TPO_ENV_FILE}" << ENV
export OS_DB_FLAVOR_ID=97
export OS_DB_FLAVOR_ID_RESIZE=96
export OS_DB_DATASTORE_TYPE=mysql
export OS_DB_DATASTORE_VERSION=8.4
ENV
  fi
fi

source openrc "$1" "$1"
source "${TPO_ENV_FILE}"

popd > /dev/null || return 1
